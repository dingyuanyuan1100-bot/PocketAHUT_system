package di

import (
	"testing"

	"github.com/domye/campus/router"
	"github.com/stretchr/testify/require"
)

type metadataTestModule struct{ metadata ModuleMetadata }

func (m metadataTestModule) Metadata() ModuleMetadata            { return m.metadata }
func (metadataTestModule) Register(*Context) []router.Registrant { return nil }

func TestValidateModuleSetRejectsEmptyComposition(t *testing.T) {
	_, err := ValidateModuleSet(nil)
	require.Error(t, err)
}

func TestValidateModuleSetRejectsDuplicateCapability(t *testing.T) {
	m := ModuleMetadata{ID: "alpha", OwnerPath: "internal/alpha", Access: []AccessScope{AccessPublic}, DataScopes: []DataScope{DataPublic}, Effects: []EffectClass{EffectRead}}
	_, err := ValidateModuleSet([]Module{metadataTestModule{m}, metadataTestModule{m}})
	require.Error(t, err)
}

func TestValidateModuleSetAcceptsCompleteMetadata(t *testing.T) {
	m := ModuleMetadata{ID: "alpha", OwnerPath: "internal/alpha", Access: []AccessScope{AccessPublic}, DataScopes: []DataScope{DataPublic}, Effects: []EffectClass{EffectRead}}
	got, err := ValidateModuleSet([]Module{metadataTestModule{m}})
	require.NoError(t, err)
	require.Equal(t, []ModuleMetadata{m}, got)
}
