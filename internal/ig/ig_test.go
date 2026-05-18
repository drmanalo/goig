package ig_test

import (
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"lekat.uk/goig/internal/ig"
)

func TestAuthenticate(t *testing.T) {
	r := require.New(t)

	err := godotenv.Overload("../../.env")
	r.NoError(err)
	igc := ig.New()

	err = igc.Authenticate()
	r.NoError(err)
	r.Equal("Z4MHRK", igc.AccountId)
	r.NotEmpty(igc.AccessToken)
	r.NotEmpty(igc.RefreshToken)

	// token should expire in about 60 seconds from now
	now := time.Now()
	expectedMax := now.Add(1700 * time.Second)

	r.True(igc.TokenExpiry.After(expectedMax),
		"tokenExpiry should be after 30 minutes, got %v", igc.AccessToken)
}
