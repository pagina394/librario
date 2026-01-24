// SPDX-FileCopyrightText: 2025 The Página 394 Team <hello@pagina394.com>
//
// SPDX-License-Identifier: AGPL-3.0-only

package cover

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"

	"git.sr.ht/~jamesponddotco/imgdiet-go"
	"go.cipher.host/x/xerrors"
	"go.cipher.host/x/xnet/xhttp"
)

const (
	// ErrMissingURLs is returned when no URLs are provided to the Fetcher.
	ErrMissingURLs xerrors.Error = "no cover URLs provided"

	// ErrNoValidImages is returned when no valid images are found by the
	// Fetcher.
	ErrNoValidImages xerrors.Error = "no valid cover images found"

	// ErrDownloadImage is returned when the Fetcher fails to download a cover
	// image for whatever reason.
	ErrDownloadImage xerrors.Error = "failed to download cover image"

	// ErrUnexpectedStatus is returned when the Fetcher receives an unexpected
	// HTTP status code.
	ErrUnexpectedStatus xerrors.Error = "unexpected HTTP status code"
)

// Fetcher is an interface that represents the ability to fetch the image with
// the largest dimensions from a given list of URLs.
type Fetcher interface {
	// Fetch returns the largest image from the given URLs.
	Fetch(ctx context.Context, urls []string) (*Image, error)
}

// RemoteFetcher is an HTTP client that implements the Fetcher interface.
type RemoteFetcher struct {
	// client is the underlying HTTP client.
	client *http.Client

	// logger is the underlying logger.
	logger *slog.Logger

	// maxMetadataBytes is the maximum number of bytes to fetch for metadata.
	maxMetadataBytes int

	// maxImageBytes is the maximum size of an image to download.
	maxImageBytes int64
}

// Compile-time check to ensure RemoteFetcher implements the Fetcher interface.
var _ Fetcher = (*RemoteFetcher)(nil)

// NewRemoteFetcher creates a new RemoteFetcher instance with the provided
// http.Client.
func NewRemoteFetcher(logger *slog.Logger, client *http.Client) *RemoteFetcher {
	return &RemoteFetcher{
		client:           client,
		logger:           logger,
		maxMetadataBytes: 32 * 1024,
		maxImageBytes:    20 * 1024 * 1024,
	}
}

// Fetch returns the largest image from the given URLs.
func (rf *RemoteFetcher) Fetch(ctx context.Context, urls []string) (*Image, error) {
	if len(urls) == 0 {
		return nil, ErrMissingURLs
	}

	var (
		metadataResults = rf.fetchAllMetadata(ctx, urls)
		largest         = rf.findLargestImage(metadataResults)
	)

	if largest == nil {
		rf.logger.Warn(
			"no valid cover images found",
			slog.Any("urls", urls),
		)

		return nil, ErrNoValidImages
	}

	data, err := rf.downloadFullImage(ctx, largest.url)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDownloadImage, err)
	}

	image, err := imgdiet.Open(ctx, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	exported, err := image.Export(imgdiet.FormatJPEG, imgdiet.DefaultOptions())
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return &Image{
		Format: largest.format,
		URL:    largest.url,
		Data:   exported,
		Width:  largest.width,
		Height: largest.height,
	}, nil
}

// fetchAllMetadata fetches metadata for all URLs concurrently.
func (rf *RemoteFetcher) fetchAllMetadata(ctx context.Context, urls []string) []imageMetadata {
	var (
		results = make([]imageMetadata, len(urls))
		wg      sync.WaitGroup
	)

	for i, url := range urls {
		wg.Add(1)

		go func(idx int, imageURL string) {
			defer wg.Done()

			metadata := imageMetadata{
				url: imageURL,
			}

			info, err := rf.fetchImageMetadata(ctx, imageURL)
			if err != nil {
				rf.logger.Warn(
					"failed to fetch image metadata",
					slog.String("url", imageURL),
					slog.Any("error", err),
				)

				metadata.err = err
			} else {
				metadata.width = info.Width
				metadata.height = info.Height
				metadata.format = info.Format
			}

			results[idx] = metadata
		}(i, url)
	}

	wg.Wait()

	return results
}

// fetchImageMetadata fetches just enough data to determine image dimensions.
func (rf *RemoteFetcher) fetchImageMetadata(ctx context.Context, url string) (*Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", rf.maxMetadataBytes-1))

	resp, err := rf.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching metadata: %w", err)
	}

	defer func() {
		if err = xhttp.DrainResponseBody(resp); err != nil {
			_ = resp.Body.Close()
		}
	}()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return nil, fmt.Errorf("%w: %d", ErrUnexpectedStatus, resp.StatusCode)
	}

	var (
		limitedReader = io.LimitReader(resp.Body, int64(rf.maxMetadataBytes))
		data          = make([]byte, rf.maxMetadataBytes)
	)

	n, err := io.ReadFull(limitedReader, data)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	data = data[:n]

	return parseImage(data)
}

// findLargestImage finds the image with the largest dimensions.
func (*RemoteFetcher) findLargestImage(results []imageMetadata) *imageMetadata {
	var (
		largest   *imageMetadata
		maxPixels = 0
	)

	for i := range results {
		if results[i].err != nil {
			continue
		}

		pixels := results[i].width * results[i].height

		if pixels > maxPixels {
			maxPixels = pixels
			largest = &results[i]
		}
	}

	return largest
}

// downloadFullImage downloads the complete image.
func (rf *RemoteFetcher) downloadFullImage(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := rf.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching image: %w", err)
	}

	defer func() {
		if err = xhttp.DrainResponseBody(resp); err != nil {
			_ = resp.Body.Close()
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %d", ErrUnexpectedStatus, resp.StatusCode)
	}

	limited := io.LimitReader(resp.Body, rf.maxImageBytes)

	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("reading image data: %w", err)
	}

	return data, nil
}
