package config

import (
	"context"
	"dns-switchy/nftset"
	"fmt"
	"gopkg.in/yaml.v3"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

var BasePath string

const (
	includeHTTPTimeout      = 5 * time.Second
	maxIncludeHTTPBytes     = 4 << 20 // 4 MiB
	maxIncludeHTTPRedirects = 10
)

var (
	cgnatPrefix   = netip.MustParsePrefix("100.64.0.0/10")
	thisNetPrefix = netip.MustParsePrefix("0.0.0.0/8")
)

// IncludeFetchError indicates that fetching an HTTP(S) include rule failed.
// API handlers can match it with errors.As to return a generic error to clients
// while logging detailed transport errors on the server only.
type IncludeFetchError struct {
	Target string
	Err    error
}

func (e *IncludeFetchError) Error() string {
	return e.Err.Error()
}

func (e *IncludeFetchError) Unwrap() error {
	return e.Err
}

// isBlockedIncludeIP returns true for non-public IP addresses that must not be
// contacted when fetching HTTP(S) include rules (loopback, private, link-local,
// multicast, unspecified, CGNAT 100.64.0.0/10, 0.0.0.0/8, and IPv4-mapped IPv6
// equivalents).
func isBlockedIncludeIP(addr netip.Addr) bool {
	if !addr.IsValid() || addr.Zone() != "" {
		return true
	}
	addr = addr.Unmap()
	if addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() ||
		!addr.IsGlobalUnicast() {
		return true
	}
	if cgnatPrefix.Contains(addr) || thisNetPrefix.Contains(addr) {
		return true
	}
	return false
}

func newIncludeHTTPClient(
	lookupFn func(ctx context.Context, network, host string) ([]netip.Addr, error),
	dialFn func(ctx context.Context, network, address string) (net.Conn, error),
) *http.Client {
	if lookupFn == nil {
		lookupFn = net.DefaultResolver.LookupNetIP
	}
	if dialFn == nil {
		dialer := &net.Dialer{
			Timeout:   includeHTTPTimeout,
			KeepAlive: 30 * time.Second,
		}
		dialFn = dialer.DialContext
	}

	var transport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
	} else {
		transport = &http.Transport{}
	}
	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("invalid address %q: %w", address, err)
		}

		var addrs []netip.Addr
		if ip, parseErr := netip.ParseAddr(host); parseErr == nil {
			addrs = []netip.Addr{ip}
		} else {
			ipNet := "ip"
			switch network {
			case "tcp4":
				ipNet = "ip4"
			case "tcp6":
				ipNet = "ip6"
			}
			resolved, lookupErr := lookupFn(ctx, ipNet, host)
			if lookupErr != nil {
				return nil, lookupErr
			}
			if len(resolved) == 0 {
				return nil, fmt.Errorf("no IP addresses resolved for host %q", host)
			}
			addrs = resolved
		}

		for _, addr := range addrs {
			if isBlockedIncludeIP(addr) {
				return nil, fmt.Errorf("blocked non-public IP address %s for host %q", addr.Unmap(), host)
			}
		}

		var lastErr error
		for _, addr := range addrs {
			conn, dialErr := dialFn(ctx, network, net.JoinHostPort(addr.Unmap().String(), port))
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		return nil, lastErr
	}

	return &http.Client{
		Timeout:   includeHTTPTimeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxIncludeHTTPRedirects {
				return fmt.Errorf("stopped after %d redirects", maxIncludeHTTPRedirects)
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fmt.Errorf("redirect to unsupported scheme %q", req.URL.Scheme)
			}
			if ip, err := netip.ParseAddr(req.URL.Hostname()); err == nil && isBlockedIncludeIP(ip) {
				return fmt.Errorf("redirect to blocked non-public IP %s", ip.Unmap())
			}
			return nil
		},
	}
}

var includeHTTPClient = newIncludeHTTPClient(nil, nil)

var v2flyCacheTTL = 24 * time.Hour

// v2flyCacheDir picks a writable directory in this preference order:
//  1. $DNS_SWITCHY_CACHE_DIR if set (lets operators pin a persistent path,
//     e.g. /etc/dns-switchy/cache on OpenWrt where /tmp and /var are tmpfs).
//  2. $HOME/.dns-switchy/cache when HOME is a real directory — procd-spawned
//     services on OpenWrt run with HOME="/", which is treated as unset here.
//  3. $TMPDIR/dns-switchy/cache as a last-resort fallback so the cache is
//     never silently disabled when the higher-priority paths aren't writable.
func v2flyCacheDir() (string, error) {
	candidates := make([]string, 0, 3)
	if custom := strings.TrimSpace(os.Getenv("DNS_SWITCHY_CACHE_DIR")); custom != "" {
		candidates = append(candidates, custom)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" {
		candidates = append(candidates, filepath.Join(home, ".dns-switchy", "cache"))
	}
	candidates = append(candidates, filepath.Join(os.TempDir(), "dns-switchy", "cache"))

	var lastErr error
	for _, dir := range candidates {
		if err := os.MkdirAll(dir, 0755); err != nil {
			lastErr = err
			continue
		}
		return dir, nil
	}
	return "", fmt.Errorf("create cache dir: all candidates failed (last: %w)", lastErr)
}

func v2flyCachePath(listName string) (string, error) {
	dir, err := v2flyCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, fmt.Sprintf("v2fly-%s.txt", listName)), nil
}

func readV2flyCache(listName string) (lines []string, fresh bool, err error) {
	path, err := v2flyCachePath(listName)
	if err != nil {
		return nil, false, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	isFresh := time.Since(info.ModTime()) < v2flyCacheTTL
	return strings.Split(string(data), "\n"), isFresh, nil
}

func writeV2flyCache(listName string, lines []string) error {
	path, err := v2flyCachePath(listName)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
}

var (
	pendingV2flyMu sync.Mutex
	pendingV2fly   = make(map[string]struct{})

	// memV2flyCache is a process-local fallback for hosts where the disk cache
	// directory is not writable (read-only container fs, hostile permissions).
	// It is populated only when writeV2flyCache fails, so the freshly downloaded
	// rules are still applied on the next reload instead of being thrown away.
	// Disk persistence remains preferred whenever it works.
	memV2flyMu    sync.Mutex
	memV2flyCache = make(map[string][]string)
)

func storeV2flyMem(name string, lines []string) {
	memV2flyMu.Lock()
	defer memV2flyMu.Unlock()
	memV2flyCache[name] = lines
}

func loadV2flyMem(name string) ([]string, bool) {
	memV2flyMu.Lock()
	defer memV2flyMu.Unlock()
	lines, ok := memV2flyCache[name]
	return lines, ok
}

func clearV2flyMem(name string) {
	memV2flyMu.Lock()
	defer memV2flyMu.Unlock()
	delete(memV2flyCache, name)
}

func markV2flyPending(name string) {
	pendingV2flyMu.Lock()
	defer pendingV2flyMu.Unlock()
	pendingV2fly[name] = struct{}{}
}

func clearV2flyPending(name string) {
	pendingV2flyMu.Lock()
	defer pendingV2flyMu.Unlock()
	delete(pendingV2fly, name)
}

func snapshotPendingV2fly() []string {
	pendingV2flyMu.Lock()
	defer pendingV2flyMu.Unlock()
	out := make([]string, 0, len(pendingV2fly))
	for k := range pendingV2fly {
		out = append(out, k)
	}
	return out
}

// StartV2flyRetry owns all v2fly network downloads. It periodically processes
// the pending set populated by fetchV2flyList (entries with missing or stale
// cache) and writes fresh cache files; on any successful download it calls
// onRefresh so the caller can reload the config and rebuild matchers.
//
// A short grace delay before the first attempt lets the DNS server bind so
// downloads do not chase a self-referential resolver during startup.
func StartV2flyRetry(ctx context.Context, interval time.Duration, onRefresh func()) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
		runV2flyAttempt(onRefresh)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runV2flyAttempt(onRefresh)
			}
		}
	}()
}

func runV2flyAttempt(onRefresh func()) {
	pending := snapshotPendingV2fly()
	if len(pending) == 0 {
		return
	}
	refreshed := false
	for _, name := range pending {
		lines, err := downloadV2flyList(name)
		if err != nil {
			log.Printf("v2fly %s: background download failed: %v", name, err)
			continue
		}
		if writeErr := writeV2flyCache(name, lines); writeErr != nil {
			// Disk persistence failed; stash the freshly downloaded rules in
			// memory so the next reload can still apply them. Keeps the
			// resolver functional on read-only filesystems.
			storeV2flyMem(name, lines)
			log.Printf("v2fly %s: cache write failed: %v (using in-memory copy)", name, writeErr)
		} else {
			clearV2flyMem(name)
		}
		clearV2flyPending(name)
		log.Printf("v2fly %s: background download succeeded (%d lines)", name, len(lines))
		refreshed = true
	}
	if refreshed && onRefresh != nil {
		onRefresh()
	}
}

type SwitchyConfig struct {
	Addr        string
	TTL         time.Duration
	Http        *HttpConfig
	Resolvers   []ResolverConfig
	NftSetTable string // 统一 nft 表/族，默认 "inet fw4"
	// ApiKey 非空时，全部 /api/* 需带 X-Api-Key 头；缺省空 = 不鉴权（向后兼容）。
	ApiKey string
	// QueryLog 控制每条 DNS 查询的日志，缺省 errors。
	QueryLog QueryLog
	// RulesetPaths is the sorted, deduplicated set of absolute local paths
	// referenced via ruleset: directives in this parsed config.
	RulesetPaths []string
}

// QueryLog 是查询日志级别：all 每条查询一行；errors 只记解析失败；off 不记。
// 缺省 errors：路由器上 syslog 是一个小环形缓冲，逐条记录会在一小时内冲掉其他服务的日志。
type QueryLog string

const (
	QueryLogAll    QueryLog = "all"
	QueryLogErrors QueryLog = "errors"
	QueryLogOff    QueryLog = "off"
)

func parseQueryLog(s string) (QueryLog, error) {
	switch v := QueryLog(strings.ToLower(strings.TrimSpace(s))); v {
	case "":
		return QueryLogErrors, nil
	case QueryLogAll, QueryLogErrors, QueryLogOff:
		return v, nil
	default:
		return "", fmt.Errorf("invalid query_log %q: want all, errors or off", s)
	}
}

// DefaultNftSetTable 是 add element 的目标表/族，对应路由器 fw4 的 inet 表。
const DefaultNftSetTable = "inet fw4"

type HttpConfig struct {
	Network string
	Addr    string
}

func (h *HttpConfig) String() string {
	if h == nil {
		return ""
	}
	if h.Network == "tcp" {
		return h.Addr
	}
	return fmt.Sprintf("%s:%s", h.Network, h.Addr)
}

func (h *HttpConfig) CreateListener() (net.Listener, error) {
	if h.Network == "unix" {
		if err := os.RemoveAll(h.Addr); err != nil {
			return nil, err
		}
	}
	return net.Listen(h.Network, h.Addr)
}

type _SwitchyConfig struct {
	Addr        string                   `yaml:"addr,omitempty"`
	TTL         time.Duration            `yaml:"ttl,omitempty"`
	Http        string                   `yaml:"http,omitempty"`
	Resolvers   []map[string]interface{} `yaml:"resolvers,omitempty"`
	NftSetTable string                   `yaml:"nftset_table,omitempty"`
	ApiKey      string                   `yaml:"api_key,omitempty"`
	QueryLog    string                   `yaml:"query_log,omitempty"`
}

type ResolverType string

const (
	FILTER        ResolverType = "filter"
	FILE          ResolverType = "file"
	FORWARD       ResolverType = "forward"
	FORWARD_GROUP ResolverType = "forward-group"
	PRELOADER     ResolverType = "preloader"
	MOCK          ResolverType = "mock"
	MDNS          ResolverType = "mdns"
)

type ResolverConfig interface {
	Type() ResolverType
}

type FilterConfig struct {
	Name      string   `yaml:"name,omitempty"`
	Rule      []string `yaml:"rule,omitempty"`
	QueryType []string `yaml:"queryType,omitempty"`
}

func (f FilterConfig) Type() ResolverType {
	return FILTER
}

// NftSetConfig 让某个 resolver 在解析成功后把 A 记录写进一个 nftables 集合。
// 只有显式配了 NftSet 的 resolver 才写集合；未配则行为完全不变。本期仅 IPv4。
type NftSetConfig struct {
	NftSet    string        `yaml:"nftset,omitempty"`     // A 记录集合名，如 corp4（本期仅 IPv4）
	NftSetTTL time.Duration `yaml:"nftset_ttl,omitempty"` // 元素 timeout，须 ≥ 该 resolver 生效缓存 TTL
}

type FileConfig struct {
	Location        string            `yaml:"location,omitempty"`
	RefreshInterval time.Duration     `yaml:"refreshInterval,omitempty"`
	FileType        string            `yaml:"fileType,omitempty"`
	ExtraContent    string            `yaml:"extraContent,omitempty"`
	ExtraConfig     map[string]string `yaml:"extraConfig,omitempty"`
	NftSetConfig    `yaml:",inline"`
}

func (h FileConfig) Type() ResolverType {
	return FILE
}

type ForwardConfig struct {
	Name           string        `yaml:"name,omitempty"`
	TTL            time.Duration `yaml:"ttl,omitempty"`
	BreakOnFail    bool          `yaml:"break-on-fail,omitempty"`
	Rule           []string      `yaml:"rule,omitempty"`
	UpstreamConfig `yaml:",inline"`
	Upstreams      []UpstreamConfig `yaml:"upstreams,omitempty"`
	NftSetConfig   `yaml:",inline"`
}

type DnsConfig struct {
	ServerIP []net.IP      `yaml:"serverIP,omitempty"`
	Timeout  time.Duration `yaml:"timeout,omitempty"`
}

func (f ForwardConfig) Type() ResolverType {
	return FORWARD
}

type UpstreamConfig struct {
	Url    string    `yaml:"url,omitempty"`
	Config DnsConfig `yaml:"config,omitempty"`
}

type PreloaderConfig struct {
	ForwardConfig `yaml:",inline"`
}

func (p PreloaderConfig) Type() ResolverType {
	return PRELOADER
}

type MockConfig struct {
	Rule      []string `yaml:"rule,omitempty"`
	QueryType []string `yaml:"queryType,omitempty"`
	Answer    string
}

func (m MockConfig) Type() ResolverType {
	return MOCK
}

// MdnsConfig 配置 mDNS 桥接 resolver(querier-only,见 docs/adr/0001)。
// Interface 必填:组播组加错接口是静默故障(永远 miss),必须显式指定 LAN 口。
type MdnsConfig struct {
	Interface   string        `yaml:"interface,omitempty"`    // 组播出入接口,必填,如 br-lan
	TTL         time.Duration `yaml:"ttl,omitempty"`          // 命中 A 记录的正缓存,默认 1m
	NegativeTTL time.Duration `yaml:"negative-ttl,omitempty"` // miss 的负缓存,默认 30s
	Timeout     time.Duration `yaml:"timeout,omitempty"`      // 组播等待窗口,默认 1s
	Rule        []string      `yaml:"rule,omitempty"`         // 缺省 [local]
}

func (m MdnsConfig) Type() ResolverType {
	return MDNS
}

func ParseConfig(contentReader io.Reader) (*SwitchyConfig, error) {
	_config := _SwitchyConfig{}
	basePath := inferParseBasePath(contentReader)
	err := yaml.NewDecoder(contentReader).Decode(&_config)
	if err != nil {
		return nil, fmt.Errorf("error parsing config file: %s", err)
	}
	resolverConfigs := make([]ResolverConfig, 0, len(_config.Resolvers))
	rulesets := make(map[string]struct{})
	for index, resolver := range _config.Resolvers {
		resolverType, err := extractResolverType(resolver, index)
		if err != nil {
			return nil, err
		}
		marshal, _ := yaml.Marshal(resolver)
		var filter ResolverConfig
		switch ResolverType(resolverType) {
		case FILTER:
			filter = &FilterConfig{}
		case FILE:
			filter = &FileConfig{}
		case FORWARD, FORWARD_GROUP:
			filter = &ForwardConfig{}
		case MOCK:
			filter = &MockConfig{}
		case PRELOADER:
			filter = &PreloaderConfig{}
		case MDNS:
			filter = &MdnsConfig{}
		default:
			return nil, fmt.Errorf("unknown resolver type: %s", resolverType)
		}
		err = yaml.Unmarshal(marshal, filter)
		if err != nil {
			return nil, fmt.Errorf("marshal resolver type: %s fail, %s", resolverType, err)
		}
		if err = normalizeResolverRules(filter, basePath, rulesets); err != nil {
			return nil, err
		}
		resolverConfigs = append(resolverConfigs, filter)
	}
	httpConfig, err := ParseHttpAddr(_config.Http)
	if err != nil {
		return nil, err
	}
	nftSetTable := strings.TrimSpace(_config.NftSetTable)
	if nftSetTable == "" {
		nftSetTable = DefaultNftSetTable
	}
	// 写了 api_key 但内容全是空白：拒绝启动，而不是静默按「不鉴权」跑。
	// 这两件事外观几乎一样（配置里明明有 api_key），后果却相反——一个是锁门，
	// 一个是全 LAN 可写。要关鉴权就整行删掉，意图必须是显式的。
	apiKey := strings.TrimSpace(_config.ApiKey)
	if _config.ApiKey != "" && apiKey == "" {
		return nil, fmt.Errorf("api_key is whitespace-only; remove the key entirely to disable auth")
	}
	queryLog, err := parseQueryLog(_config.QueryLog)
	if err != nil {
		return nil, err
	}
	warnNftSetTTL(resolverConfigs, _config.TTL)
	return &SwitchyConfig{
		Addr:         _config.Addr,
		TTL:          _config.TTL,
		Http:         httpConfig,
		Resolvers:    resolverConfigs,
		NftSetTable:  nftSetTable,
		ApiKey:       apiKey,
		QueryLog:     queryLog,
		RulesetPaths: sortedSetKeys(rulesets),
	}, nil
}

// warnNftSetTTL 校验 nftset 元素 timeout 不短于该 resolver 的生效缓存 TTL（计划 §3.2）：
// 集合只在 cache-miss 时刷新，若 nftset_ttl 短于缓存 TTL，缓存命中期内集合条目可能
// 提前过期、漏标流量。非致命，仅记日志告警，以免热重载时因配置时序问题中断加载。
//
// 生效缓存 TTL 的取值对应 server.go 写缓存时用的 upstream.TTL()：resolver 自身配了
// 正 TTL 用其值，否则回退到顶层 ttl（globalTTL，<=0 表示交由运行期 calcTTL 推导，无从
// 在此静态判定，跳过告警）。
func warnNftSetTTL(resolvers []ResolverConfig, globalTTL time.Duration) {
	for _, rc := range resolvers {
		spec, ok := nftSetSpecOf(rc)
		if !ok || spec.NftSet == "" || spec.NftSetTTL <= 0 {
			continue
		}
		effectiveTTL := globalTTL
		if own, ok := resolverOwnTTL(rc); ok && own > 0 {
			effectiveTTL = own
		}
		// 写集合有去重窗口（nftset.DedupWindow）：被跳过的那次解析仍会缓存满 effectiveTTL，
		// 集合条目最多早一个窗口过期，所以要多留出一个窗口。
		if need := effectiveTTL + nftset.DedupWindow(spec.NftSetTTL); effectiveTTL > 0 && spec.NftSetTTL < need {
			log.Printf("nftset %s: nftset_ttl %s shorter than effective cache ttl %s + write dedup window %s; "+
				"set elements may expire while answers are still cached", spec.NftSet, spec.NftSetTTL, effectiveTTL, nftset.DedupWindow(spec.NftSetTTL))
		}
	}
}

// nftSetSpecOf 提取一个 resolver 配置里的 NftSetConfig（仅 forward/preloader/file 有）。
func nftSetSpecOf(rc ResolverConfig) (NftSetConfig, bool) {
	switch c := rc.(type) {
	case *ForwardConfig:
		return c.NftSetConfig, true
	case *PreloaderConfig:
		return c.NftSetConfig, true
	case *FileConfig:
		return c.NftSetConfig, true
	default:
		return NftSetConfig{}, false
	}
}

// resolverOwnTTL 返回 resolver 自身配置的缓存 TTL（forward/preloader 有 ttl 字段；
// file 走 NoCache、无自身 TTL，回退到顶层 ttl）。
func resolverOwnTTL(rc ResolverConfig) (time.Duration, bool) {
	switch c := rc.(type) {
	case *ForwardConfig:
		return c.TTL, true
	case *PreloaderConfig:
		return c.TTL, true
	default:
		return 0, false
	}
}

func ParseRule(rules []string) ([]string, error) {
	parsedRules, err := parseRule(rules, nil, BasePath, nil)
	if err != nil {
		return nil, err
	}
	return parsedRules, nil
}

func extractResolverType(resolver map[string]interface{}, index int) (string, error) {
	rawType, ok := resolver["type"]
	if !ok {
		return "", fmt.Errorf("resolver[%d] missing type", index)
	}
	resolverType, ok := rawType.(string)
	if !ok {
		return "", fmt.Errorf("resolver[%d] type must be string, got %T", index, rawType)
	}
	resolverType = strings.TrimSpace(resolverType)
	if resolverType == "" {
		return "", fmt.Errorf("resolver[%d] type must not be empty", index)
	}
	return resolverType, nil
}

func inferParseBasePath(contentReader io.Reader) string {
	if BasePath != "" {
		return BasePath
	}

	type namedReader interface {
		Name() string
	}

	readerWithName, ok := contentReader.(namedReader)
	if !ok {
		return BasePath
	}

	fileName := strings.TrimSpace(readerWithName.Name())
	if fileName == "" {
		return BasePath
	}

	absoluteName, err := filepath.Abs(fileName)
	if err != nil {
		return filepath.Dir(fileName)
	}
	return filepath.Dir(absoluteName)
}

func normalizeResolverRules(resolverConfig ResolverConfig, basePath string, rulesets map[string]struct{}) error {
	var (
		rules  []string
		assign func([]string)
	)

	switch config := resolverConfig.(type) {
	case *FilterConfig:
		rules = config.Rule
		assign = func(parsed []string) { config.Rule = parsed }
	case *ForwardConfig:
		rules = config.Rule
		assign = func(parsed []string) { config.Rule = parsed }
	case *PreloaderConfig:
		rules = config.Rule
		assign = func(parsed []string) { config.Rule = parsed }
	case *MockConfig:
		rules = config.Rule
		assign = func(parsed []string) { config.Rule = parsed }
	case *MdnsConfig:
		rules = config.Rule
		assign = func(parsed []string) { config.Rule = parsed }
	default:
		return nil
	}
	if rules == nil {
		return nil
	}

	parsedRules, err := parseRule(rules, nil, basePath, rulesets)
	if err != nil {
		return err
	}
	assign(parsedRules)
	return nil
}

func parseRule(rules []string, visited map[string]struct{}, basePath string, rulesets map[string]struct{}) ([]string, error) {
	if visited == nil {
		visited = make(map[string]struct{})
	}
	parsedRules := make([]string, 0, len(rules))
	for _, s := range rules {
		rule := strings.TrimSpace(s)
		if rule == "" || strings.HasPrefix(rule, "#") {
			continue
		}

		cmdType, target, hasCommand := strings.Cut(rule, ":")
		if !hasCommand {
			parsedRules = append(parsedRules, rule)
			continue
		}

		cmdType = strings.TrimSpace(strings.ToLower(cmdType))

		switch cmdType {
		case "include":
			resolvedTarget, isHTTP, err := resolveIncludeTarget(target, basePath)
			if err != nil {
				return nil, err
			}
			if _, ok := visited[resolvedTarget]; ok {
				return nil, fmt.Errorf("include cycle detected: %s", resolvedTarget)
			}

			visited[resolvedTarget] = struct{}{}
			targetRules, err := readIncludeRules(resolvedTarget, isHTTP)
			if err != nil {
				delete(visited, resolvedTarget)
				return nil, err
			}
			nestedParsed, err := parseRule(targetRules, visited, basePath, rulesets)
			delete(visited, resolvedTarget)
			if err != nil {
				return nil, err
			}
			parsedRules = append(parsedRules, nestedParsed...)

		case "ruleset":
			absPath, err := resolveRulesetPath(target, basePath)
			if err != nil {
				return nil, err
			}
			if rulesets != nil {
				rulesets[absPath] = struct{}{}
			}
			parsedRules = append(parsedRules, loadRulesetFile(absPath)...)

		case "v2fly":
			listName := strings.TrimSpace(target)
			if listName == "" {
				return nil, fmt.Errorf("v2fly list name is empty")
			}
			lines, err := fetchV2flyList(listName)
			if err != nil {
				return nil, err
			}
			parsedRules = append(parsedRules, parseV2flyRules(lines)...)

		default:
			parsedRules = append(parsedRules, rule)
		}
	}
	return parsedRules, nil
}

func resolveIncludeTarget(target string, basePath string) (string, bool, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", false, fmt.Errorf("include target is empty")
	}

	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		parsedURL, err := url.Parse(target)
		if err != nil {
			return "", true, fmt.Errorf("invalid include url %s: %w", target, err)
		}
		return parsedURL.String(), true, nil
	}

	resolvedTarget := target
	if basePath != "" && !filepath.IsAbs(resolvedTarget) {
		resolvedTarget = filepath.Join(basePath, resolvedTarget)
	}
	absoluteTarget, err := filepath.Abs(resolvedTarget)
	if err != nil {
		return "", false, fmt.Errorf("resolve include path %s fail: %w", target, err)
	}
	return filepath.Clean(absoluteTarget), false, nil
}

func readIncludeRules(target string, isHTTP bool) ([]string, error) {
	var (
		reader io.ReadCloser
		err    error
	)

	if isHTTP {
		resp, requestErr := includeHTTPClient.Get(target)
		if requestErr != nil {
			return nil, &IncludeFetchError{
				Target: target,
				Err:    fmt.Errorf("request include %s fail: %w", target, requestErr),
			}
		}
		if resp.StatusCode != http.StatusOK {
			closeErr := resp.Body.Close()
			if closeErr != nil {
				return nil, &IncludeFetchError{
					Target: target,
					Err:    fmt.Errorf("request include %s fail: status %s and close body: %w", target, resp.Status, closeErr),
				}
			}
			return nil, &IncludeFetchError{
				Target: target,
				Err:    fmt.Errorf("request include %s fail: status %s", target, resp.Status),
			}
		}
		reader = resp.Body
	} else {
		reader, err = os.Open(target)
		if err != nil {
			return nil, fmt.Errorf("open include %s fail: %w", target, err)
		}
	}

	var all []byte
	if isHTTP {
		all, err = io.ReadAll(io.LimitReader(reader, maxIncludeHTTPBytes+1))
	} else {
		all, err = io.ReadAll(reader)
	}
	closeErr := reader.Close()
	if err != nil {
		readErr := fmt.Errorf("read include %s fail: %w", target, err)
		if isHTTP {
			return nil, &IncludeFetchError{Target: target, Err: readErr}
		}
		return nil, readErr
	}
	if isHTTP && int64(len(all)) > maxIncludeHTTPBytes {
		return nil, &IncludeFetchError{
			Target: target,
			Err:    fmt.Errorf("include %s exceeds max size of %d bytes", target, maxIncludeHTTPBytes),
		}
	}
	if closeErr != nil {
		cErr := fmt.Errorf("close include %s fail: %w", target, closeErr)
		if isHTTP {
			return nil, &IncludeFetchError{Target: target, Err: cErr}
		}
		return nil, cErr
	}
	return strings.Split(string(all), "\n"), nil
}

// v2flyPendingSentinel keeps a v2fly:<list> rule from collapsing the resolver
// to AcceptAll while the cache is being fetched in the background. The .invalid
// TLD is reserved by RFC 6761, so this domain can never resolve nor match a
// real query — the resolver effectively contributes nothing from this entry
// until the background download writes a real cache and the config reloads.
const v2flyPendingSentinel = "full:__v2fly_pending__.invalid"

func fetchV2flyList(listName string) ([]string, error) {
	if lines, ok := loadV2flyMem(listName); ok {
		log.Printf("v2fly %s: using in-memory rules (disk cache unwritable)", listName)
		clearV2flyPending(listName)
		return lines, nil
	}
	cached, fresh, cacheErr := readV2flyCache(listName)
	if cacheErr == nil {
		if fresh {
			log.Printf("v2fly %s: using cached rules", listName)
			clearV2flyPending(listName)
			return cached, nil
		}
		log.Printf("v2fly %s: using stale cached rules; scheduling background refresh", listName)
		markV2flyPending(listName)
		return cached, nil
	}

	log.Printf("v2fly %s: no cache; scheduling background download", listName)
	markV2flyPending(listName)
	return []string{v2flyPendingSentinel}, nil
}

func downloadV2flyList(listName string) ([]string, error) {
	v2flyURL := fmt.Sprintf("https://raw.githubusercontent.com/v2fly/domain-list-community/release/%s.txt", listName)
	return readIncludeRules(v2flyURL, true)
}

func parseV2flyRules(lines []string) []string {
	rules := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		prefix, value, hasPrefix := strings.Cut(line, ":")
		if !hasPrefix {
			rules = append(rules, stripV2flyAttrs(line))
			continue
		}

		prefix = strings.TrimSpace(strings.ToLower(prefix))
		value = stripV2flyAttrs(strings.TrimSpace(value))
		if value == "" {
			continue
		}

		switch prefix {
		case "domain":
			rules = append(rules, value)
		case "full", "keyword", "regexp":
			rules = append(rules, prefix+":"+value)
		default:
			continue
		}
	}
	return rules
}

// stripV2flyAttrs removes @attribute tags from a v2fly domain value.
// e.g. "a.alimama.cn:@ads" → "a.alimama.cn"
func stripV2flyAttrs(s string) string {
	if idx := strings.Index(s, ":@"); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func ParseHttpAddr(str string) (*HttpConfig, error) {
	if str == "" {
		return nil, nil
	}
	tcpAddr, err := net.ResolveTCPAddr("", str)
	if err == nil {
		return &HttpConfig{"tcp", tcpAddr.String()}, nil
	}
	port, err := strconv.Atoi(str)
	if err == nil {
		return &HttpConfig{"tcp", fmt.Sprintf(":%d", port)}, nil
	}
	if strings.HasPrefix(str, "unix:") {
		return &HttpConfig{"unix", str[5:]}, nil
	}
	return nil, fmt.Errorf("invalid http address: %s", str)
}
