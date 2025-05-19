package ig_test

import (
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

func TestAuthenticate(t *testing.T) {
	r := require.New(t)

	igc := &ig.IGClient{Client: resty.New()}

	auth := igc.Authenticate()
	r.NoError(auth)
	r.Equal("Z4MHRK", igc.AccountId)
	r.NotEmpty(igc.AccessToken)
	r.NotEmpty(igc.RefreshToken)

	// token should expire in about 60 seconds from now
	now := time.Now()
	expectedMin := now.Add(50 * time.Second)
	expectedMax := now.Add(70 * time.Second)

	r.True(igc.TokenExpiry.After(expectedMin) && igc.TokenExpiry.Before(expectedMax),
		"tokenExpiry should be within 50-70 seconds from now, got: %v", igc.TokenExpiry)
}
