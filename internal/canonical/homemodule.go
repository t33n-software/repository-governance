package canonical

import (
	"fmt"
	"strconv"
	"strings"
)

// HomeModuleAddress returns the addressable module path of the home module
// exactly as the tenant's tooling module pins it. The require line of the
// tooling module is the fact owner of the home module identity: it carries
// the major suffix of semantic import versioning, so a home published as an
// addressable major resolves to that major instead of the stale unsuffixed
// path. The match accepts the hosting candidate unchanged (majors below two
// carry no suffix) or with a "/vN" suffix where N is at least two; a suffix
// below two is not a legal module path and fails closed. Anything besides
// exactly one home pin fails closed: the module path is never reconstructed
// from the hosting identity alone.
//
// Convention: docs/conventions/verification/home-module-address-derivation.md
func HomeModuleAddress(toolsModule []byte, hostingIdentity string) (string, error) {
	candidate := "github.com/" + hostingIdentity
	addressed := ""
	record := func(module string) error {
		matched, err := matchesHomeCandidate(candidate, module)
		if err != nil {
			return err
		}
		if !matched {
			return nil
		}
		if addressed != "" {
			return fmt.Errorf("the tenant tooling module pins the home module more than once: %q and %q", addressed, module)
		}
		addressed = module
		return nil
	}
	inBlock := false
	for _, raw := range strings.Split(strings.ReplaceAll(string(toolsModule), "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if index := strings.Index(line, "//"); index >= 0 {
			line = strings.TrimSpace(line[:index])
		}
		if line == "" {
			continue
		}
		if inBlock {
			if line == ")" {
				inBlock = false
				continue
			}
			fields := strings.Fields(line)
			if len(fields) > 0 {
				if err := record(fields[0]); err != nil {
					return "", err
				}
			}
			continue
		}
		if line == "require (" {
			inBlock = true
			continue
		}
		if rest, found := strings.CutPrefix(line, "require "); found {
			fields := strings.Fields(rest)
			if len(fields) > 0 {
				if err := record(fields[0]); err != nil {
					return "", err
				}
			}
		}
	}
	if inBlock {
		return "", fmt.Errorf("tools module contains an unterminated require block")
	}
	if addressed == "" {
		return "", fmt.Errorf("the tenant tooling module does not pin the home module %q", candidate)
	}
	return addressed, nil
}

// matchesHomeCandidate reports whether a required module path addresses the
// home module: the candidate itself or its suffixed major "/vN" with N at
// least two. A suffix below two violates semantic import versioning and
// fails closed.
func matchesHomeCandidate(candidate, module string) (bool, error) {
	if module == candidate {
		return true, nil
	}
	suffix, suffixed := strings.CutPrefix(module, candidate+"/v")
	if !suffixed {
		return false, nil
	}
	major, err := strconv.Atoi(suffix)
	if err != nil || major < 2 {
		return false, fmt.Errorf("the home module pin %q carries an illegal major suffix", module)
	}
	return true, nil
}
