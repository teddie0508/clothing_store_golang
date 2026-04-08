package handler

import (
	"clothing-store/internal/service"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type UploadHandler struct {
    svc        *service.ProductService
    uploadPath string // thư mục lưu ảnh, ví dụ "./uploads"
}

func NewUploadHandler(svc *service.ProductService, uploadPath string) *UploadHandler {
    return &UploadHandler{svc: svc, uploadPath: uploadPath}
}

// HandleUpload xử lý POST /api/products/{id}/image
func (h *UploadHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Access-Control-Allow-Origin", "*")
    w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
    if r.Method == http.MethodOptions {
        w.WriteHeader(http.StatusNoContent)
        return
    }
    if r.Method != http.MethodPost {
        writeError(w, http.StatusMethodNotAllowed, "method not allowed")
        return
    }

    // Lấy product ID từ URL
    id := strings.TrimPrefix(r.URL.Path, "/api/products/")
    id = strings.TrimSuffix(id, "/image")

    // ParseMultipartForm — parse request chứa file
    // 10 << 20 = 10MB — giới hạn kích thước file tối đa
    if err := r.ParseMultipartForm(10 << 20); err != nil {
        writeError(w, http.StatusBadRequest, "file too large (max 10MB)")
        return
    }

    // Lấy file từ form field tên "image"
    file, header, err := r.FormFile("image")
    if err != nil {
        writeError(w, http.StatusBadRequest, "missing image field")
        return
    }
    defer file.Close() // đóng file sau khi xử lý xong

    // Kiểm tra loại file — chỉ chấp nhận ảnh
    ext := strings.ToLower(filepath.Ext(header.Filename))
    allowedExts := map[string]bool{
        ".jpg": true, ".jpeg": true,
        ".png": true, ".webp": true,
    }
    if !allowedExts[ext] {
        writeError(w, http.StatusBadRequest, "only jpg, png, webp allowed")
        return
    }

    // Tạo tên file unique bằng timestamp — tránh trùng tên
    // Ví dụ: 1714000000000000000.jpg
    filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
    savePath := filepath.Join(h.uploadPath, filename)

    // Tạo file trên disk
    dst, err := os.Create(savePath)
    if err != nil {
        writeError(w, http.StatusInternalServerError, "failed to save file")
        return
    }
    defer dst.Close()

    // Copy nội dung file upload vào file trên disk
    if _, err := io.Copy(dst, file); err != nil {
        writeError(w, http.StatusInternalServerError, "failed to write file")
        return
    }

    // Lưu đường dẫn vào DB
    imageURL := "/uploads/" + filename
    if err := h.svc.UpdateImage(id, imageURL); err != nil {
        writeError(w, http.StatusInternalServerError, "failed to update product image")
        return
    }

    writeJSON(w, http.StatusOK, map[string]string{
        "image_url": imageURL,
        "message":   "image uploaded successfully",
    })
}