package maps

import (
	"os"
	"testing"
)

// Building plans and saved games are looked up relative to the repository root.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
