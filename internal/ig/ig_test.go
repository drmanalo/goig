package ig_test

import (
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

func TestAuthenticate(t *testing.T) {
	r := require.New(t)

	igc := &ig.IGClient{Client: resty.New()}

	auth := igc.Authenticate()
	r.NoError(auth)

	r.Equal("Z4MHRK", igc.AccountID)
	r.NotEmpty(igc.AccessToken)
	r.NotEmpty(igc.RefreshToken)
}
