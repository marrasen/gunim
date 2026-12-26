// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The gunim Authors

// gunim change: this file is gunim's.

//go:build darwin || freebsd || linux || netbsd || windows

package glfw

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"runtime"
)

// MaxClipboardImage is the most bytes [GetClipboardImage] copies: a bitmap of three 4K screens takes 100 million.
const MaxClipboardImage = 256 << 20

// ErrClipboardImageTooLarge is returned for a picture on the clipboard of more than [MaxClipboardImage] bytes.
var ErrClipboardImageTooLarge = errors.New("glfw: the clipboard's picture is too large")

// A ClipboardImage is a picture made ready for [SetClipboardImage], the PNG it came from and, where the platform
// keeps a picture as a bitmap too, that bitmap; or one that [GetClipboardImage] copied, as either.
type ClipboardImage struct {
	png []byte
	// dib is the picture as a CF_DIBV5 bitmap, on Windows.
	dib []byte
}

// PNG returns the picture as a PNG file's bytes: the PNG it holds as it is, or else its bitmap, encoded. Encoding a
// large bitmap takes a good part of a second, so it is for a goroutine other than the main one. It returns nil for a
// nil picture.
func (c *ClipboardImage) PNG() ([]byte, error) {
	if c == nil {
		return nil, nil
	}
	if c.png != nil || c.dib == nil {
		return c.png, nil
	}
	img, err := decodeDIB(c.dib)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&b, img); err != nil {
		return nil, fmt.Errorf("glfw: encoding the clipboard's picture: %w", err)
	}
	return b.Bytes(), nil
}

// PrepareClipboardImage readies the PNG file's bytes b for [SetClipboardImage]. It does the slow part, decoding the
// picture and writing it again in the form the platform keeps, so it is for a goroutine other than the main one.
// It keeps a copy of b. A nil b readies an empty clipboard.
func PrepareClipboardImage(b []byte) (*ClipboardImage, error) {
	if b == nil {
		return &ClipboardImage{}, nil
	}
	img := &ClipboardImage{png: bytes.Clone(b)}
	if runtime.GOOS != "windows" {
		if _, err := png.DecodeConfig(bytes.NewReader(b)); err != nil {
			return nil, fmt.Errorf("glfw: the clipboard's picture is not a PNG: %w", err)
		}
		return img, nil
	}
	pic, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("glfw: the clipboard's picture is not a PNG: %w", err)
	}
	img.dib = encodeDIBV5(pic)
	return img, nil
}

// SetClipboardImage replaces what the clipboard holds with img, or empties it when img holds no picture. It must
// run on the main thread.
func SetClipboardImage(img *ClipboardImage) error {
	if !_glfw.initialized {
		return NotInitialized
	}
	return platformSetClipboardImage(img)
}
