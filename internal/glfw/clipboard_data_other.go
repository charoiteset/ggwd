// Copyright 2026 The ggwd Authors
// SPDX-License-Identifier: Apache-2.0

//go:build darwin || windows

package glfw

import (
	"errors"
	"fmt"
)

// platformGetClipboardData is not yet done for the clipboards of macOS and
// Windows, which name their types otherwise than by MIME type.
func platformGetClipboardData(mimes []string) ([]byte, string, error) {
	return nil, "", fmt.Errorf("glfw: clipboard data other than text: %w", errors.ErrUnsupported)
}
