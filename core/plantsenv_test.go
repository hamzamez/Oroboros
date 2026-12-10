package core

import (
	"os"
	"strings"
	"testing"
)

// ORO_PLANTS NAMES A SUBSET OF THE REGISTRY (PlantsFromEnv): a name no registry has, a fault named without its package
// included, is refused, not skipped (readers-2026-12-10). Planted: PlantUnknownPlantSkipped, and it is skipped again.
func TestAnUnknownPlantIsRefused(t *testing.T) {
	refused := func(env string) (why string) {
		old, had := os.LookupEnv("ORO_PLANTS")
		os.Setenv("ORO_PLANTS", env)
		defer func() {
			if had {
				os.Setenv("ORO_PLANTS", old)
			} else {
				os.Unsetenv("ORO_PLANTS")
			}
			if p := recover(); p != nil {
				why = p.(string)
			}
		}()
		PlantsFromEnv()
		return ""
	}
	if why := refused("PlantPrefixMinusUnary"); !strings.Contains(why, "PlantPrefixMinusUnary (no registry") {
		t.Errorf("a fault named without its package: want it refused, got %q", why)
	}
	if why := refused("core.PlantPrefixMinusUnary=x"); !strings.Contains(why, "of another kind") {
		t.Errorf("a value given to a bool's name: want it refused, got %q", why)
	}
	if why := refused("core.PlantPrefixMinusUnary"); why != "" || !PlantPrefixMinusUnary {
		t.Errorf("a registered name: want it switched on, got %q, %v", why, PlantPrefixMinusUnary)
	}
	PlantPrefixMinusUnary = false
	PlantUnknownPlantSkipped = true
	why := refused("PlantPrefixMinusUnary")
	PlantUnknownPlantSkipped = false
	if why != "" {
		t.Errorf("PlantUnknownPlantSkipped: still refused, so this test cannot see the rule: %q", why)
	}
}
