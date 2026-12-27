package config

import (
	"fmt"
	"log"
	"regexp"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

const (
	// rulesetPendingSentinel keeps a ruleset:<path> entry from collapsing the
	// resolver to AcceptAll when the file cannot be read or parsed and no prior
	// good load is cached in memory. .invalid is reserved by RFC 6761.
	rulesetPendingSentinel = "full:__ruleset_pending__.invalid"

	// rulesetEmptySentinel keeps a ruleset:<path> entry from collapsing the
	// resolver to AcceptAll when the file loads cleanly but contains zero
	// supported domain rules.
	rulesetEmptySentinel = "full:__ruleset_empty__.invalid"
)

var (
	rulesetCacheMu sync.Mutex
	rulesetCache   = make(map[string][]string)
)

func storeRulesetCache(absPath string, rules []string) {
	cp := make([]string, len(rules))
	copy(cp, rules)
	rulesetCacheMu.Lock()
	rulesetCache[absPath] = cp
	rulesetCacheMu.Unlock()
}

func loadRulesetCache(absPath string) ([]string, bool) {
	rulesetCacheMu.Lock()
	rules, ok := rulesetCache[absPath]
	rulesetCacheMu.Unlock()
	if !ok {
		return nil, false
	}
	cp := make([]string, len(rules))
	copy(cp, rules)
	return cp, true
}

// resolveRulesetPath validates and resolves a local ruleset path strictly
// inside basePath using os.OpenRoot. HTTP/HTTPS URLs, absolute paths, parent
// traversals, escaping symlinks, and non-regular files are rejected.
func resolveRulesetPath(target, basePath string) (string, string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", "", fmt.Errorf("ruleset path is empty")
	}
	lower := strings.ToLower(target)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return "", "", fmt.Errorf("ruleset only supports local files, got URL: %s", target)
	}

	relPath, absPath, err := CheckConfinedFileOrNotExist(basePath, target)
	if err != nil {
		return "", "", fmt.Errorf("invalid ruleset path %q: %w", target, err)
	}
	return relPath, absPath, nil
}

// loadRulesetFile reads and parses a local ruleset file inside basePath
// without failing config loading on transient I/O or parse errors. On failure
// it falls back to the last cached successful result for absPath, or
// rulesetPendingSentinel if none exists. On zero valid domain rules it returns
// rulesetEmptySentinel.
func loadRulesetFile(basePath, relPath, absPath string) []string {
	data, err := ReadConfinedFile(basePath, relPath, MaxLocalFileBytes)
	if err != nil {
		if cached, ok := loadRulesetCache(absPath); ok {
			log.Printf("ruleset %s: load failed (%v); keeping %d cached rule(s)", absPath, err, len(cached))
			return cached
		}
		log.Printf("ruleset %s: load failed (%v); using pending sentinel", absPath, err)
		return []string{rulesetPendingSentinel}
	}

	rules, skipped, err := parseRulesetContent(data, absPath)
	if err != nil {
		if cached, ok := loadRulesetCache(absPath); ok {
			log.Printf("ruleset %s: parse failed (%v); keeping %d cached rule(s)", absPath, err, len(cached))
			return cached
		}
		log.Printf("ruleset %s: parse failed (%v); using pending sentinel", absPath, err)
		return []string{rulesetPendingSentinel}
	}

	if len(rules) == 0 {
		log.Printf("ruleset %s: loaded 0 rule(s), skipped %d (using empty sentinel)", absPath, skipped)
		sentinel := []string{rulesetEmptySentinel}
		storeRulesetCache(absPath, sentinel)
		return sentinel
	}

	log.Printf("ruleset %s: loaded %d rule(s), skipped %d", absPath, len(rules), skipped)
	storeRulesetCache(absPath, rules)
	return rules
}

// parseRulesetContent auto-detects YAML payload lists (classical or domain
// entries) and plain-text line lists.
func parseRulesetContent(data []byte, path string) ([]string, int, error) {
	var doc yaml.Node
	yamlErr := yaml.Unmarshal(data, &doc)
	if yamlErr == nil {
		if payloadNode, ok := findYAMLPayloadNode(&doc); ok {
			entries, extraSkipped, err := decodeYAMLPayload(payloadNode)
			if err != nil {
				return nil, 0, err
			}
			rules, skipped := parseRulesetEntries(entries, path)
			return rules, skipped + extraSkipped, nil
		}
	} else if looksLikeYAMLPayload(data) {
		return nil, 0, fmt.Errorf("parse yaml payload: %w", yamlErr)
	}

	lines := strings.Split(string(data), "\n")
	rules, skipped := parseRulesetEntries(lines, path)
	return rules, skipped, nil
}

func findYAMLPayloadNode(doc *yaml.Node) (*yaml.Node, bool) {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil, false
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, false
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Kind == yaml.ScalarNode && root.Content[i].Value == "payload" {
			return root.Content[i+1], true
		}
	}
	return nil, false
}

func decodeYAMLPayload(node *yaml.Node) ([]string, int, error) {
	if node == nil || node.Tag == "!!null" {
		return nil, 0, nil
	}
	if node.Kind != yaml.SequenceNode {
		return nil, 0, fmt.Errorf("ruleset payload must be a list")
	}
	entries := make([]string, 0, len(node.Content))
	skipped := 0
	for _, item := range node.Content {
		if item.Kind == yaml.ScalarNode && item.Tag != "!!null" {
			entries = append(entries, item.Value)
		} else {
			skipped++
		}
	}
	return entries, skipped, nil
}

func looksLikeYAMLPayload(data []byte) bool {
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "payload:") {
			return true
		}
	}
	return false
}

func parseRulesetEntries(entries []string, path string) ([]string, int) {
	rules := make([]string, 0, len(entries))
	skipped := 0
	for _, raw := range entries {
		entry := strings.TrimSpace(raw)
		if entry == "" || strings.HasPrefix(entry, "#") {
			continue
		}

		if strings.Contains(entry, ",") {
			typ, rest, _ := strings.Cut(entry, ",")
			typ = strings.ToUpper(strings.TrimSpace(typ))
			switch typ {
			case "DOMAIN-SUFFIX":
				val, _, _ := strings.Cut(rest, ",")
				val = strings.TrimSpace(val)
				if val == "" {
					skipped++
					continue
				}
				rules = append(rules, val)
			case "DOMAIN":
				val, _, _ := strings.Cut(rest, ",")
				val = strings.TrimSpace(val)
				if val == "" {
					skipped++
					continue
				}
				rules = append(rules, "full:"+val)
			case "DOMAIN-KEYWORD":
				val, _, _ := strings.Cut(rest, ",")
				val = strings.TrimSpace(val)
				if val == "" {
					skipped++
					continue
				}
				rules = append(rules, "keyword:"+val)
			case "DOMAIN-REGEX":
				// Keep the full remainder so quantifier commas like {1,3} survive.
				val := strings.TrimSpace(rest)
				if val == "" {
					skipped++
					continue
				}
				if _, err := regexp.Compile(val); err != nil {
					log.Printf("ruleset %s: skip invalid regexp %q: %v", path, val, err)
					skipped++
					continue
				}
				rules = append(rules, "regexp:"+val)
			default:
				skipped++
			}
			continue
		}

		if entry == "MATCH" {
			skipped++
			continue
		}

		switch {
		case strings.HasPrefix(entry, "+."):
			domain := strings.TrimSpace(entry[2:])
			if domain == "" {
				skipped++
				continue
			}
			rules = append(rules, domain)
		case strings.HasPrefix(entry, "*."):
			domain := strings.TrimSpace(entry[2:])
			if domain == "" {
				skipped++
				continue
			}
			rules = append(rules, domain)
		case strings.HasPrefix(entry, "."):
			domain := strings.TrimSpace(entry[1:])
			if domain == "" {
				skipped++
				continue
			}
			rules = append(rules, domain)
		default:
			rules = append(rules, "full:"+entry)
		}
	}
	return rules, skipped
}

func sortedSetKeys(set map[string]struct{}) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
