package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type role string

const (
	ingestionRole role = "ingestion"
	indexingRole  role = "indexing"
	searchRole    role = "search"
)

var allRoles = []role{ingestionRole, indexingRole, searchRole}

var errNoRole = errors.New("a worker needs at least one role")

type roleSet []role

func parseRoles(setting string) (roleSet, error) {
	roles := roleSet{}
	for _, name := range strings.Split(setting, ",") {
		candidate := role(strings.ToLower(strings.TrimSpace(name)))
		if candidate == "" || slices.Contains(roles, candidate) {
			continue
		}
		if !slices.Contains(allRoles, candidate) {
			return nil, fmt.Errorf("unknown role %q (known: %s)", candidate, roleSet(allRoles))
		}
		roles = append(roles, candidate)
	}
	if len(roles) == 0 {
		return nil, errNoRole
	}
	return roles, nil
}

func (roles roleSet) has(candidate role) bool {
	return slices.Contains(roles, candidate)
}

func (roles roleSet) needsDatamart() bool {
	return roles.has(indexingRole) || roles.has(searchRole)
}

func (roles roleSet) String() string {
	names := make([]string, 0, len(roles))
	for _, assigned := range roles {
		names = append(names, string(assigned))
	}
	return strings.Join(names, ",")
}
