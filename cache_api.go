package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"dns-switchy/resolver"
)

// apiCacheClearHandler serves POST /api/cache/clear，body {"target":"global"} 或
// {"target":"preloader","name":"<名字>"}。
//
// 两类缓存互不包含：preloader 的应答不进全局缓存（TTL() 为 -1），清全局缓存也碰不到
// preloader 自己的缓存，所以分成两个目标。preloader 按名字只清那一个；name 必填，
// 否则「没给名字」和「清那个未命名的 preloader」分不开。
func (s *DnsSwitchyServer) apiCacheClearHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if g, bad := s.guardWrite(r); bad {
		http.Error(w, g.message, g.status)
		return
	}
	var req struct {
		Target string `json:"target"`
		Name   string `json:"name"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxConfigBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, bodyErrStatus(err), map[string]interface{}{"ok": false, "error": err.Error()})
		return
	}
	switch req.Target {
	case "global":
		s.dnsCache.Clear()
		log.Println("global cache cleared via API")
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	case "preloader":
		if req.Name == "" {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": "name is required for target preloader"})
			return
		}
		gen := s.acquireGen()
		defer s.releaseGen(gen)
		cleared := false
		if gen != nil {
			for _, res := range gen.resolvers {
				if pl, ok := res.(*resolver.Preloader); ok && pl.Forward != nil && pl.Name == req.Name {
					pl.ClearCache()
					cleared = true
				}
			}
		}
		if !cleared {
			writeJSON(w, http.StatusNotFound, map[string]interface{}{"ok": false, "error": fmt.Sprintf("no running preloader named %q", req.Name)})
			return
		}
		log.Printf("preloader %s cache cleared via API", req.Name)
		writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
	default:
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"ok": false, "error": `target must be "global" or "preloader"`})
	}
}
