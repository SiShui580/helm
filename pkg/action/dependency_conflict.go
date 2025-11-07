/*
Copyright The Helm Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package action

import (
	"fmt"
	"strings"

	"github.com/Masterminds/semver/v3"

	ci "helm.sh/helm/v4/pkg/chart/interfaces"
)

// DependencyConflict represents a dependency conflict
// It contains information about the conflicting dependency, the required version,
// and the conflicting version

type DependencyConflict struct {
	Name         string
	RequiredBy   string
	RequiredVer  string
	ConflictingBy string
	ConflictingVer string
}

// String returns a string representation of the dependency conflict
func (dc *DependencyConflict) String() string {
	return fmt.Sprintf("Dependency conflict: %s\n- Required by %s: %s\n- Conflicting by %s: %s",
		dc.Name, dc.RequiredBy, dc.RequiredVer, dc.ConflictingBy, dc.ConflictingVer)
}

// CheckDependencyConflicts checks for version conflicts in the dependencies
// It returns a slice of DependencyConflict if any conflicts are found, nil otherwise
func CheckDependencyConflicts(ch ci.Charter) ([]*DependencyConflict, error) {
	// Create a map to track dependencies and their versions
	depMap := make(map[string]map[string]string) // depName -> (chartName -> version)
	
	// Traverse the dependency tree
	return traverseDependencies(ch, "", depMap)
}

// traverseDependencies traverses the dependency tree recursively and checks for conflicts
func traverseDependencies(ch ci.Charter, parentName string, depMap map[string]map[string]string) ([]*DependencyConflict, error) {
	var conflicts []*DependencyConflict
	
	ac, err := ci.NewAccessor(ch)
	if err != nil {
		return nil, err
	}
	
	chartName := ac.Name()
	
	// Check all direct dependencies
	for _, dep := range ac.Dependencies() {
		dac, err := ci.NewAccessor(dep)
		if err != nil {
			return nil, err
		}
		
		depName := dac.Name()
		depVersion := dac.Version()
		
		// Check if we already have this dependency from another chart
		if chartVersions, exists := depMap[depName]; exists {
			// Check if this version conflicts with any existing version
			for existingChart, existingVersion := range chartVersions {
				if existingVersion != depVersion {
					// Check if versions are compatible
					if !areVersionsCompatible(existingVersion, depVersion) {
						// Create a conflict
						conflict := &DependencyConflict{
							Name:         depName,
							RequiredBy:   existingChart,
							RequiredVer:  existingVersion,
							ConflictingBy: chartName,
							ConflictingVer: depVersion,
						}
						conflicts = append(conflicts, conflict)
					}
				}
			}
		}
		
		// Add this dependency to the map
		if _, exists := depMap[depName]; !exists {
			depMap[depName] = make(map[string]string)
		}
		depMap[depName][chartName] = depVersion
		
		// Recursively check transitive dependencies
		childConflicts, err := traverseDependencies(dep, chartName, depMap)
		if err != nil {
			return nil, err
		}
		
		conflicts = append(conflicts, childConflicts...)
	}
	
	return conflicts, nil
}

// areVersionsCompatible checks if two version strings are compatible
// This implementation checks if they are exactly the same version
// For more sophisticated checking, we could use semantic version constraints
func areVersionsCompatible(ver1, ver2 string) bool {
	// Parse versions
	v1, err1 := semver.NewVersion(ver1)
	v2, err2 := semver.NewVersion(ver2)
	
	if err1 != nil || err2 != nil {
		// If either version is not a valid semantic version, assume they are compatible
		// This is a conservative approach
		return true
	}
	
	// For now, we check if they are exactly the same version
	// In the future, we could check if they are in the same major version or compatible ranges
	return v1.Equal(v2)
}