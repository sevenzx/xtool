package xtool

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"

	"github.com/pkg/errors"
)

// CompressImage 接受一个图片字节切片和压缩质量
// 返回压缩后的图片字节切片
func CompressImage(imgBytes []byte, quality int) ([]byte, error) {
	// 解码图片
	img, format, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode image")
	}

	// 创建一个字节缓冲区来保存压缩后的图片
	var compressedImg bytes.Buffer

	// 根据图片格式进行不同的压缩处理
	switch format {
	case "jpeg", "jpg":
		if err = compressJPEG(&compressedImg, img, quality); err != nil {
			return nil, err
		}
	case "png":
		if err = compressPNG(&compressedImg, img, quality); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("unsupported image format: " + format)
	}

	// 返回压缩后的字节切片
	return compressedImg.Bytes(), nil
}

// compressJPEG 压缩 JPEG 图片
func compressJPEG(buf *bytes.Buffer, img image.Image, quality int) error {
	return jpeg.Encode(buf, img, &jpeg.Options{Quality: quality})
}

// compressPNG 压缩 PNG 图片，根据 JPEG 质量设置压缩级别
func compressPNG(buf *bytes.Buffer, img image.Image, quality int) error {
	var pngCompression png.CompressionLevel
	switch {
	case quality >= 90:
		pngCompression = png.BestCompression // -3
	case quality >= 75:
		pngCompression = png.DefaultCompression // 0
	case quality >= 50:
		pngCompression = png.BestSpeed // -2
	default:
		pngCompression = png.NoCompression // -1
	}

	pngEncoder := png.Encoder{CompressionLevel: pngCompression}
	return pngEncoder.Encode(buf, img)
}
