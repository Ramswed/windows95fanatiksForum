package utils

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	MaxFileSize     = 20 * 1024 * 1024
	UploadDir       = "web/static/uploads"
	MaxImageWidth   = 800
	MaxImageHeight  = 600
	JPEGQuality     = 85
)

var AllowedImageTypes = map[string]bool{
	"image/jpeg": true,
	"image/jpg":  true,
	"image/png":  true,
	"image/gif":  true,
}

func ValidateImageFile(fileHeader *multipart.FileHeader) error {
	if fileHeader.Size > MaxFileSize {
		return fmt.Errorf("image file is too large. Maximum size is 20MB")
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if !AllowedImageTypes[contentType] {
		return fmt.Errorf("unsupported image type. Only JPEG, PNG, and GIF are allowed")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif"}
	validExt := false
	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			validExt = true
			break
		}
	}
	if !validExt {
		return fmt.Errorf("unsupported file extension. Only .jpg, .jpeg, .png, and .gif are allowed")
	}

	return nil
}

func resizeImage(img image.Image) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width <= MaxImageWidth && height <= MaxImageHeight {
		return img
	}

	var newWidth, newHeight int
	if width > height {
		newWidth = MaxImageWidth
		newHeight = (height * MaxImageWidth) / width
	} else {
		newHeight = MaxImageHeight
		newWidth = (width * MaxImageHeight) / height
	}

	resized := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := (x * width) / newWidth
			srcY := (y * height) / newHeight
			resized.Set(x, y, img.At(srcX, srcY))
		}
	}

	return resized
}

func decodeImage(src io.Reader, ext string) (image.Image, error) {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return jpeg.Decode(src)
	case ".png":
		return png.Decode(src)
	case ".gif":
		return gif.Decode(src)
	default:
		return nil, fmt.Errorf("unsupported image format: %s", ext)
	}
}

func encodeImage(dst io.Writer, img image.Image, ext string) error {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return jpeg.Encode(dst, img, &jpeg.Options{Quality: JPEGQuality})
	case ".png":
		return png.Encode(dst, img)
	case ".gif":
		return gif.Encode(dst, img, nil)
	default:
		return fmt.Errorf("unsupported image format: %s", ext)
	}
}

func SaveUploadedImage(fileHeader *multipart.FileHeader) (string, error) {
	if err := ValidateImageFile(fileHeader); err != nil {
		return "", err
	}

	if err := os.MkdirAll(UploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %v", err)
	}

	ext := filepath.Ext(fileHeader.Filename)
	filename := fmt.Sprintf("post_%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(UploadDir, filename)

	src, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %v", err)
	}
	defer src.Close()

	img, err := decodeImage(src, ext)
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %v", err)
	}

	resizedImg := resizeImage(img)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %v", err)
	}
	defer dst.Close()

	if err := encodeImage(dst, resizedImg, ext); err != nil {
		return "", fmt.Errorf("failed to encode image: %v", err)
	}

	return fmt.Sprintf("/uploads/%s", filename), nil
}

func DeleteImageFile(imagePath string) error {
	if imagePath == "" {
		return nil
	}

	imagePath = strings.TrimPrefix(imagePath, "/uploads/")
	
	fullPath := filepath.Join(UploadDir, imagePath)
	
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return nil
	}

	return os.Remove(fullPath)
}
