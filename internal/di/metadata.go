package di

import (
	"fmt"
	"regexp"
	"strings"
)

// AccessScope describes who can reach at least one route or execution surface
// owned by a module. It is intentionally coarse; route-level middleware remains
// the source of truth for an individual endpoint.
type AccessScope string

const (
	AccessPublic        AccessScope = "public"
	AccessAuthenticated AccessScope = "authenticated_user"
	AccessAdmin         AccessScope = "admin"
	AccessSystem        AccessScope = "system_background"
)

// DataScope describes the identity/ownership class of data a capability touches.
// Multiple values are expected for mixed public/user/admin modules.
type DataScope string

const (
	DataPublic      DataScope = "public_content"
	DataUserBound   DataScope = "user_bound"
	DataCredential  DataScope = "credential_material"
	DataOperational DataScope = "operational"
)

// EffectClass describes externally meaningful effects a module can cause.
// Read includes reads from local stores and external providers.
type EffectClass string

const (
	EffectRead             EffectClass = "read"
	EffectLocalMutation    EffectClass = "local_mutation"
	EffectUpstreamMutation EffectClass = "upstream_mutation"
	EffectBackground       EffectClass = "background_execution"
)

// ModuleMetadata is the machine-readable capability ownership record carried by
// every production DI module. The module implementation, not a separate YAML
// file, owns this metadata so composition and ownership cannot silently drift.
type ModuleMetadata struct {
	ID         string        `json:"id"`
	OwnerPath  string        `json:"owner_path"`
	Access     []AccessScope `json:"access"`
	DataScopes []DataScope   `json:"data_scopes"`
	Effects    []EffectClass `json:"effects"`
}

var moduleIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func validateModuleMetadata(m ModuleMetadata) error {
	if !moduleIDPattern.MatchString(m.ID) {
		return fmt.Errorf("invalid capability id %q", m.ID)
	}
	if m.OwnerPath != "internal/"+m.ID {
		return fmt.Errorf("capability %q owner_path must be %q, got %q", m.ID, "internal/"+m.ID, m.OwnerPath)
	}
	if len(m.Access) == 0 || len(m.DataScopes) == 0 || len(m.Effects) == 0 {
		return fmt.Errorf("capability %q must declare non-empty access, data scopes, and effects", m.ID)
	}
	if err := validateAccess(m.Access); err != nil {
		return fmt.Errorf("capability %q: %w", m.ID, err)
	}
	if err := validateDataScopes(m.DataScopes); err != nil {
		return fmt.Errorf("capability %q: %w", m.ID, err)
	}
	if err := validateEffects(m.Effects); err != nil {
		return fmt.Errorf("capability %q: %w", m.ID, err)
	}
	return nil
}

func validateAccess(values []AccessScope) error {
	allowed := map[AccessScope]bool{AccessPublic: true, AccessAuthenticated: true, AccessAdmin: true, AccessSystem: true}
	seen := map[AccessScope]bool{}
	for _, v := range values {
		if !allowed[v] {
			return fmt.Errorf("unknown access scope %q", v)
		}
		if seen[v] {
			return fmt.Errorf("duplicate access scope %q", v)
		}
		seen[v] = true
	}
	return nil
}

func validateDataScopes(values []DataScope) error {
	allowed := map[DataScope]bool{DataPublic: true, DataUserBound: true, DataCredential: true, DataOperational: true}
	seen := map[DataScope]bool{}
	for _, v := range values {
		if !allowed[v] {
			return fmt.Errorf("unknown data scope %q", v)
		}
		if seen[v] {
			return fmt.Errorf("duplicate data scope %q", v)
		}
		seen[v] = true
	}
	return nil
}

func validateEffects(values []EffectClass) error {
	allowed := map[EffectClass]bool{EffectRead: true, EffectLocalMutation: true, EffectUpstreamMutation: true, EffectBackground: true}
	seen := map[EffectClass]bool{}
	for _, v := range values {
		if !allowed[v] {
			return fmt.Errorf("unknown effect class %q", v)
		}
		if seen[v] {
			return fmt.Errorf("duplicate effect class %q", v)
		}
		seen[v] = true
	}
	return nil
}

// ValidateModuleSet validates the exact production composition and returns its
// metadata in composition order. Duplicate IDs/owner paths fail closed.
func ValidateModuleSet(modules []Module) ([]ModuleMetadata, error) {
	if len(modules) == 0 {
		return nil, fmt.Errorf("production module set is empty")
	}
	metadata := make([]ModuleMetadata, 0, len(modules))
	ids := map[string]bool{}
	owners := map[string]bool{}
	for _, module := range modules {
		m := module.Metadata()
		if err := validateModuleMetadata(m); err != nil {
			return nil, err
		}
		if ids[m.ID] {
			return nil, fmt.Errorf("duplicate capability id %q", m.ID)
		}
		if owners[m.OwnerPath] {
			return nil, fmt.Errorf("duplicate capability owner path %q", m.OwnerPath)
		}
		ids[m.ID] = true
		owners[m.OwnerPath] = true
		metadata = append(metadata, m)
	}
	return metadata, nil
}

// MetadataLine is a stable, human-readable projection suitable for logs and
// generated manifests without introducing a second ownership source of truth.
func MetadataLine(m ModuleMetadata) string {
	access := make([]string, len(m.Access))
	for i, v := range m.Access {
		access[i] = string(v)
	}
	data := make([]string, len(m.DataScopes))
	for i, v := range m.DataScopes {
		data[i] = string(v)
	}
	effects := make([]string, len(m.Effects))
	for i, v := range m.Effects {
		effects[i] = string(v)
	}
	return fmt.Sprintf("%s owner=%s access=%s data=%s effects=%s", m.ID, m.OwnerPath, strings.Join(access, ","), strings.Join(data, ","), strings.Join(effects, ","))
}
