package campusmap

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/domye/campus/config"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

var allowedImageTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

func (h *Handler) Upload(c *gin.Context) {
	kind := c.DefaultQuery("kind", "place")
	maxMB := config.CampusMapPlaceImageMaxMB()
	if kind == "overlay" {
		maxMB = config.CampusMapOverlayImageMaxMB()
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxMB<<20)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, fmt.Sprintf("请选择不超过 %d MB 的图片", maxMB)))
		return
	}
	defer file.Close()
	urlPath, err := saveImage(file, header, kind)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, err.Error()))
		return
	}
	response.Success(c, gin.H{"url": urlPath})
}

func saveImage(file multipart.File, header *multipart.FileHeader, kind string) (string, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", err
	}
	contentType := http.DetectContentType(head[:n])
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return "", fmt.Errorf("仅支持 JPEG、PNG 或 WebP 图片")
	}
	if original := strings.ToLower(filepath.Ext(header.Filename)); original != "" && original != ext && !(original == ".jpeg" && ext == ".jpg") {
		return "", fmt.Errorf("图片扩展名与文件内容不一致")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	dir := filepath.Clean(config.CampusMapUploadDir())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%s-%s%s", kind, time.Now().Format("20060102"), hex.EncodeToString(random), ext)
	target := filepath.Join(dir, name)
	resolved, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(resolved, root+string(os.PathSeparator)) {
		return "", fmt.Errorf("非法上传路径")
	}
	out, err := os.OpenFile(resolved, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return "", err
	}
	written := false
	defer func() {
		_ = out.Close()
		if !written {
			_ = os.Remove(resolved)
		}
	}()
	if _, err := io.Copy(out, file); err != nil {
		return "", err
	}
	written = true
	return config.CampusMapPublicBaseURL() + "/" + name, nil
}
