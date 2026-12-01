package azurecaf

import (
	"regexp"
	"strings"
	"testing"
)

func TestAPICenterDefinitionsHaveNoCAFSlug(t *testing.T) {
	for resourceType := range resourceTypesWithoutCAFSlug {
		resource, exists := ResourceDefinitions[resourceType]
		if !exists {
			t.Errorf("missing API Center resource definition %q", resourceType)
			continue
		}
		if resource.CafPrefix != "" {
			t.Errorf("%s unexpectedly has CAF slug %q", resourceType, resource.CafPrefix)
		}
		if mappedType, exists := ResourceMaps[""]; exists && isResourceWithoutCAFSlug(mappedType) {
			t.Fatalf("empty CAF slug incorrectly maps to API Center resource %q", mappedType)
		}

		validation := regexp.MustCompile(resource.ValidationRegExp)
		if !validation.MatchString("abc") || !validation.MatchString(strings.Repeat("a", 90)) {
			t.Errorf("%s rejects valid API Center name lengths", resourceType)
		}
		if validation.MatchString("ab") || validation.MatchString("a_b") || validation.MatchString(strings.Repeat("a", 91)) {
			t.Errorf("%s accepts an invalid API Center name", resourceType)
		}

		name, err := getResourceName(
			resourceType,
			"-",
			nil,
			"api-center-name",
			nil,
			"",
			ConventionCafClassic,
			false,
			false,
			true,
			false,
			[]string{"name", "slug", "random", "suffixes", "prefixes"},
		)
		if err != nil {
			t.Errorf("%s could not generate a valid name: %v", resourceType, err)
		} else if name != "api-center-name" {
			t.Errorf("%s generated %q; expected no unrelated CAF slug", resourceType, name)
		}
	}
}
