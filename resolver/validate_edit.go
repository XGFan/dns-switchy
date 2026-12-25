package resolver

import (
	"dns-switchy/config"
	"dns-switchy/nftset"
	"fmt"
	"net"
	"os"
	"strings"
)

// StrictValidateForEdit performs the extra, save-time validation the web config
// editor needs before persisting a config. The normal construction path
// (CreateResolvers / NewForward / NewFile) is lenient: NewFile->update only logs
// a bad path, and NewForward only fails when *all* upstreams are unparseable.
// This function promotes those tolerated inputs into explicit pre-save errors:
//
//   - file resolver: location (unless "system") must stat (exist) on disk
//   - every forward/preloader upstream URL must be parseable
//   - non-empty nftset / nftset_table identifiers must pass allowlist validation
//   - resolver type must be a known type
//
// It returns the first error found, or nil when the config passes.
func StrictValidateForEdit(conf *config.SwitchyConfig) error {
	if conf == nil {
		return fmt.Errorf("nil config")
	}
	if conf.NftSetTable != "" {
		if err := nftset.ValidateTableSpec(strings.TrimSpace(conf.NftSetTable)); err != nil {
			return err
		}
	}
	for i, rc := range conf.Resolvers {
		if err := strictValidateResolver(rc); err != nil {
			return fmt.Errorf("resolver[%d]: %w", i, err)
		}
	}
	return nil
}

func strictValidateResolver(rc config.ResolverConfig) error {
	switch rc.Type() {
	case config.FILTER, config.MOCK:
		return nil
	case config.FILE:
		return strictValidateFile(rc.(*config.FileConfig))
	case config.FORWARD, config.FORWARD_GROUP:
		return strictValidateForward(rc.(*config.ForwardConfig))
	case config.PRELOADER:
		return strictValidateForward(&rc.(*config.PreloaderConfig).ForwardConfig)
	case config.MDNS:
		return strictValidateMdns(rc.(*config.MdnsConfig))
	default:
		return fmt.Errorf("unknown resolver type %s", rc.Type())
	}
}

// strictValidateMdns 把 mdns 的两类部署期错误拦在保存时:interface 缺失/不存在。
// 与运行时 NewMdns 的建链失败相比,这里让 web 编辑器在写盘前就报错。
func strictValidateMdns(mc *config.MdnsConfig) error {
	name := strings.TrimSpace(mc.Interface)
	if name == "" {
		return fmt.Errorf("mdns resolver requires interface")
	}
	if _, err := net.InterfaceByName(name); err != nil {
		return fmt.Errorf("mdns interface %q not found: %w", name, err)
	}
	return nil
}

func strictValidateFile(fc *config.FileConfig) error {
	if fc.NftSet != "" {
		if err := nftset.ValidateSetName(fc.NftSet); err != nil {
			return err
		}
	}
	// "system" is resolved to the OS hosts path at construction time; skip it.
	if fc.Location == "" || fc.Location == "system" {
		return nil
	}
	if _, err := os.Stat(fc.Location); err != nil {
		return fmt.Errorf("file location %q not accessible: %w", fc.Location, err)
	}
	return nil
}

func strictValidateForward(fc *config.ForwardConfig) error {
	if fc.NftSet != "" {
		if err := nftset.ValidateSetName(fc.NftSet); err != nil {
			return fmt.Errorf("forward %q: %w", fc.Name, err)
		}
	}
	urls := make([]config.UpstreamConfig, 0, len(fc.Upstreams)+1)
	if fc.UpstreamConfig.Url != "" {
		urls = append(urls, fc.UpstreamConfig)
	}
	urls = append(urls, fc.Upstreams...)
	if len(urls) == 0 {
		return fmt.Errorf("forward %q has no upstream", fc.Name)
	}
	for _, uc := range urls {
		up, err := createUpStream(uc)
		if err != nil {
			return fmt.Errorf("forward %q upstream %q invalid: %w", fc.Name, uc.Url, err)
		}
		// createUpStream opens an upstream; close the throwaway so it does not leak.
		_ = up.Close()
	}
	return nil
}
