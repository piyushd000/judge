// Package keystore provides encrypted, Fernet-compatible storage for API keys.
// It is fully compatible with the Python implementation (PBKDF2-HMAC-SHA256
// derived key, Fernet AES-128-CBC + HMAC-SHA256 token format), so keystores
// created by the Python backend keep working.
package keystore

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"judge/internal/config"
)

type entry struct {
	APIKey         string   `json:"api_key"`
	BaseURL        *string  `json:"base_url"`
	Temperature    *float64 `json:"temperature"`
	MaxTokens      *int     `json:"max_tokens"`
	OrganizationID *string  `json:"organization_id"`
}

type KeyStore struct {
	path string
	key  []byte
	mu   sync.Mutex
}

var Store *KeyStore

func Init() error {
	saltFile := filepath.Join(config.DataDir, ".key_salt")
	var salt []byte
	if b, err := os.ReadFile(saltFile); err == nil && len(b) == 16 {
		salt = b
	} else {
		salt = make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return err
		}
		if err := os.WriteFile(saltFile, salt, 0o600); err != nil {
			return err
		}
	}

	seed := os.Getenv("JUDGE_SECRET_SEED")
	if seed == "" {
		if b, err := os.ReadFile("/etc/machine-id"); err == nil {
			seed = string(b)
		}
	}
	if seed == "" {
		seed = os.Getenv("USER") + "_default_seed"
	}

	Store = &KeyStore{
		path: config.KeystorePath,
		key:  pbkdf2Key([]byte(seed), salt, 100000, 32),
	}
	return nil
}

// pbkdf2Key implements PBKDF2-HMAC-SHA256.
func pbkdf2Key(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hashLen := prf.Size()
	numBlocks := (keyLen + hashLen - 1) / hashLen
	var dk []byte
	buf := make([]byte, 4)
	for block := 1; block <= numBlocks; block++ {
		prf.Reset()
		prf.Write(salt)
		binary.BigEndian.PutUint32(buf, uint32(block))
		prf.Write(buf)
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for n := 1; n < iter; n++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for i := range t {
				t[i] ^= u[i]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

// fernetDecrypt decrypts a Fernet token produced by the Python cryptography lib.
func fernetDecrypt(key []byte, token []byte) ([]byte, error) {
	raw := make([]byte, base64.URLEncoding.DecodedLen(len(token)))
	n, err := base64.URLEncoding.Decode(raw, token)
	if err != nil {
		return nil, err
	}
	raw = raw[:n]
	if len(raw) < 33 || raw[0] != 0x80 {
		return nil, os.ErrInvalid
	}
	body := raw[:len(raw)-32]
	macSum := raw[len(raw)-32:]
	encKey := key[:16]
	signKey := key[16:32]

	mac := hmac.New(sha256.New, signKey)
	mac.Write(body)
	if subtle.ConstantTimeCompare(mac.Sum(nil), macSum) != 1 {
		return nil, os.ErrInvalid
	}

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil, err
	}
	iv := body[9:25]
	ct := body[25:]
	if len(ct)%16 != 0 || len(ct) == 0 {
		return nil, os.ErrInvalid
	}
	plain := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ct)
	pad := int(plain[len(plain)-1])
	if pad == 0 || pad > 16 || pad > len(plain) {
		return nil, os.ErrInvalid
	}
	return plain[:len(plain)-pad], nil
}

// fernetEncrypt produces a Fernet token compatible with the Python lib.
func fernetEncrypt(key []byte, plaintext []byte) ([]byte, error) {
	encKey := key[:16]
	signKey := key[16:32]
	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil, err
	}

	// PKCS7 pad
	pad := 16 - len(plaintext)%16
	padded := make([]byte, len(plaintext)+pad)
	copy(padded, plaintext)
	for i := len(plaintext); i < len(padded); i++ {
		padded[i] = byte(pad)
	}

	iv := make([]byte, 16)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)

	ts := uint64(time.Now().Unix())
	head := make([]byte, 9)
	head[0] = 0x80
	binary.BigEndian.PutUint64(head[1:9], ts)

	body := append(append(head, iv...), ct...)
	mac := hmac.New(sha256.New, signKey)
	mac.Write(body)
	token := append(body, mac.Sum(nil)...)

	out := make([]byte, base64.URLEncoding.EncodedLen(len(token)))
	base64.URLEncoding.Encode(out, token)
	return out, nil
}

func (s *KeyStore) load() map[string]entry {
	data := map[string]entry{}
	b, err := os.ReadFile(s.path)
	if err != nil {
		return data
	}
	decrypted, err := fernetDecrypt(s.key, b)
	if err != nil {
		return data
	}
	_ = json.Unmarshal(decrypted, &data)
	return data
}

func (s *KeyStore) save(data map[string]entry) {
	serialized, _ := json.Marshal(data)
	encrypted, err := fernetEncrypt(s.key, serialized)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o755)
	_ = os.WriteFile(s.path, encrypted, 0o600)
}

func (s *KeyStore) SetKey(providerID, apiKey string, baseURL *string, temperature *float64, maxTokens *int, organizationID *string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.load()
	e := data[providerID]
	e.APIKey = apiKey
	e.BaseURL = baseURL
	e.Temperature = temperature
	e.MaxTokens = maxTokens
	e.OrganizationID = organizationID
	data[providerID] = e
	s.save(data)
}

func (s *KeyStore) GetKey(providerID string) *string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.load()[providerID]; ok && e.APIKey != "" {
		v := e.APIKey
		return &v
	}
	envMap := map[string]string{
		"openai":     "OPENAI_API_KEY",
		"anthropic":  "ANTHROPIC_API_KEY",
		"gemini":     "GEMINI_API_KEY",
		"openrouter": "OPENROUTER_API_KEY",
	}
	if envVar, ok := envMap[providerID]; ok {
		if v := os.Getenv(envVar); v != "" {
			return &v
		}
	}
	return nil
}

func (s *KeyStore) GetBaseURL(providerID string) *string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.load()[providerID]; ok {
		return e.BaseURL
	}
	return nil
}

func (s *KeyStore) RemoveKey(providerID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.load()
	delete(data, providerID)
	s.save(data)
}

func (s *KeyStore) ListConfigured() map[string]entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load()
}
