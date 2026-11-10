// Package a imports gomock; its tests import gomock too, and two other mock libraries.
package a

import "github.com/golang/mock/gomock"

// Stub keeps the import used.
const Stub = gomock.Stub
