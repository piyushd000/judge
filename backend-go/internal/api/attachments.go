package api

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"judge/internal/config"
	"judge/internal/db"
)

// UploadAttachment POST /api/attachments/upload (multipart file upload).
func UploadAttachment(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		apiError(w, 400, "Filename required")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil || header.Filename == "" {
		apiError(w, 400, "Filename required")
		return
	}
	defer file.Close()

	attID := newUUID()
	cleanName := filepath.Base(header.Filename)
	destPath := filepath.Join(config.AttachmentsDir, attID+"_"+cleanName)

	hasher := sha256.New()
	out, err := os.Create(destPath)
	if err != nil {
		apiError(w, 500, "Failed to store attachment")
		return
	}
	size, copyErr := io.Copy(io.MultiWriter(out, hasher), file)
	out.Close()
	if copyErr != nil {
		apiError(w, 500, "Failed to store attachment")
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		if guessed := mime.TypeByExtension(filepath.Ext(cleanName)); guessed != "" {
			mimeType = guessed
		} else {
			mimeType = "application/octet-stream"
		}
	}

	if err := db.DB.InsertAttachment(attID, "pending", cleanName, destPath, size, mimeType); err != nil {
		apiError(w, 500, "Failed to store attachment")
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"id":        attID,
		"filename":  cleanName,
		"file_size": size,
		"mime_type": mimeType,
		"sha256":    hex.EncodeToString(hasher.Sum(nil)),
	})
}

// GetAttachment GET /api/attachments/{att_id}
func GetAttachment(w http.ResponseWriter, r *http.Request) {
	attID := r.PathValue("att_id")
	filename, filePath, mimeType, err := db.DB.GetAttachment(attID)
	if err != nil {
		apiError(w, 404, "Attachment not found")
		return
	}
	f, err := os.Open(filePath)
	if err != nil {
		apiError(w, 404, "File on disk not found")
		return
	}
	defer f.Close()

	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(filename, `"`, ``)+`"`)
	_, _ = io.Copy(w, f)
}
