// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package cover

import (
	"bytes"
	"encoding/binary"

	"go.cipher.host/x/xerrors"
)

const (
	// ErrInsufficientData is returned when the image data is too small to
	// determine the image format.
	ErrInsufficientData xerrors.Error = "insufficient data to determine image format"

	// ErrInsufficientPNGData is returned when the image data is too small to
	// determine PNG dimensions.
	ErrInsufficientPNGData xerrors.Error = "insufficient data to determine PNG dimensions"

	// ErrInsufficientGIFData is returned when the image data is too small to
	// determine GIF dimensions.
	ErrInsufficientGIFData xerrors.Error = "insufficient data to determine GIF dimensions"

	// ErrInsufficientJPGData is returned when the image data is too small to
	// determine JPEG SOF dimensions.
	ErrInsufficientJPGData xerrors.Error = "insufficient data to determine JPEG dimensions"

	// ErrUnsupportedImage is returned when the image format is not supported.
	ErrUnsupportedImage xerrors.Error = "unsupported image format; image must be JPEG, PNG, or GIF"

	// ErrInvalidJPGMarker is returned when the JPEG marker is invalid.
	ErrInvalidJPGMarker xerrors.Error = "invalid JPEG marker"

	// ErrMissingJPGMarker is returned when the JPEG marker is missing.
	ErrMissingJPGMarker xerrors.Error = "SOF marker not found in JPEG"
)

// parseImage identifies the image format and extracts dimensions from the
// header data.
func parseImage(data []byte) (*Image, error) {
	if len(data) < 16 {
		return nil, ErrInsufficientData
	}

	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return parseJPEG(data)
	case bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
		return parsePNG(data)
	case bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")):
		return parseGIF(data)
	default:
		return nil, ErrUnsupportedImage
	}
}

// parsePNG extracts dimensions from PNG header.
func parsePNG(data []byte) (*Image, error) {
	if len(data) < 24 {
		return nil, ErrInsufficientPNGData
	}

	var (
		width  = binary.BigEndian.Uint32(data[16:20])
		height = binary.BigEndian.Uint32(data[20:24])
	)

	return &Image{
		Width:  int(width),
		Height: int(height),
		Format: "png",
	}, nil
}

// parseGIF extracts dimensions from GIF header.
func parseGIF(data []byte) (*Image, error) {
	if len(data) < 10 {
		return nil, ErrInsufficientGIFData
	}

	var (
		width  = binary.LittleEndian.Uint16(data[6:8])
		height = binary.LittleEndian.Uint16(data[8:10])
	)

	return &Image{
		Width:  int(width),
		Height: int(height),
		Format: "gif",
	}, nil
}

// parseJPEG extracts dimensions from JPEG markers.
func parseJPEG(data []byte) (*Image, error) {
	offset := 2

	for offset < len(data)-9 {
		if data[offset] != 0xFF {
			return nil, ErrInvalidJPGMarker
		}

		marker := data[offset+1]
		offset += 2

		if (marker >= 0xC0 && marker <= 0xC3) ||
			(marker >= 0xC5 && marker <= 0xC7) ||
			(marker >= 0xC9 && marker <= 0xCB) ||
			(marker >= 0xCD && marker <= 0xCF) {
			if offset+7 > len(data) {
				return nil, ErrInsufficientJPGData
			}

			var (
				height = binary.BigEndian.Uint16(data[offset+3 : offset+5])
				width  = binary.BigEndian.Uint16(data[offset+5 : offset+7])
			)

			return &Image{
				Width:  int(width),
				Height: int(height),
				Format: "jpeg",
			}, nil
		}

		if marker == 0xD8 || marker == 0xD9 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}

		if offset+2 > len(data) {
			break
		}

		length := binary.BigEndian.Uint16(data[offset : offset+2])
		offset += int(length)
	}

	return nil, ErrMissingJPGMarker
}
