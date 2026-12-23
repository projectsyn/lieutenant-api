package service

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInexistentKubeConfig(t *testing.T) {
	err := os.Setenv("KUBECONFIG", "/non/existing")
	assert.NoError(t, err)
	_, err = getClientFromToken("sometoken")
	assert.Error(t, err)
}
