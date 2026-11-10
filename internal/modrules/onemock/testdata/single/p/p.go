// Package p imports one mock library, here and in q, and a non-mock testify package.
package p

import (
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

// Stub keeps the imports used.
const Stub = gomock.Stub + assert.Stub
