// Package configbridge converts only JSON emitted by the legacy NekoRay GUI.
// Native sing-box profiles are parsed by the upstream schema without rewriting.
package configbridge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const Marker = "_nekoray_generated"

type obj = map[string]any

func object(v any) obj           { o, _ := v.(map[string]any); return o }
func array(v any) []any          { a, _ := v.([]any); return a }
func str(v any) string           { s, _ := v.(string); return s }
func enabled(v any) bool         { b, _ := v.(bool); return b }
func take(o obj, key string) any { v := o[key]; delete(o, key); return v }

func strategy(v any) string {
	s := strings.ToLower(str(v))
	if s == "asis" || s == "as_is" {
		return ""
	}
	return s
}

func Decode(data []byte) ([]byte, error) {
	// Do not decode/re-encode native JSON. The upstream parser retains its own
	// extensions, and native options never pass through a lossy legacy mapper.
	if !bytes.Contains(data, []byte(`"`+Marker+`"`)) {
		return data, nil
	}
	var cfg obj
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing configuration data")
	}
	if !enabled(take(cfg, Marker)) {
		return data, nil
	}
	if err := migrate(cfg); err != nil {
		return nil, err
	}
	return json.MarshalIndent(cfg, "", "  ")
}

func dnsServer(o obj, localTag string) (obj, error) {
	if str(o["type"]) != "" {
		return o, nil
	}
	tag, address := str(o["tag"]), str(o["address"])
	if address == "local" || address == "" {
		return obj{"tag": tag, "type": "local"}, nil
	}
	if address == "fakeip" {
		return obj{"tag": tag, "type": "fakeip"}, nil
	}
	scheme, host, path := "udp", address, ""
	port := 0
	if strings.Contains(address, "://") {
		u, err := url.Parse(address)
		if err != nil || u.Hostname() == "" || u.User != nil {
			return nil, fmt.Errorf("invalid DNS endpoint for %s", tag)
		}
		scheme, host, path = u.Scheme, u.Hostname(), u.EscapedPath()
		if u.Port() != "" {
			port, _ = strconv.Atoi(u.Port())
		}
		if u.RawQuery != "" {
			path += "?" + u.RawQuery
		}
	} else if h, p, err := net.SplitHostPort(address); err == nil {
		host = h
		port, _ = strconv.Atoi(p)
	}
	switch scheme {
	case "udp", "tcp", "tls", "quic", "https", "h3":
	default:
		return nil, fmt.Errorf("unsupported legacy DNS transport %q for %s; use a native DNS configuration", scheme, tag)
	}
	if port < 0 || port > 65535 {
		return nil, fmt.Errorf("invalid DNS port for %s", tag)
	}
	out := obj{"tag": tag, "type": scheme, "server": host}
	if port > 0 {
		out["server_port"] = port
	}
	if path != "" {
		out["path"] = path
	}
	if detour := str(o["detour"]); detour != "" && detour != "direct" {
		out["detour"] = detour
	}
	if net.ParseIP(host) == nil && tag != localTag {
		if resolver := str(o["address_resolver"]); resolver != "" {
			out["domain_resolver"] = resolver
		} else {
			out["domain_resolver"] = localTag
		}
	}
	return out, nil
}

var geoCode = regexp.MustCompile(`^[a-zA-Z0-9_!@.-]+$`)

func migrate(cfg obj) error {
	if cfg == nil {
		return fmt.Errorf("configuration is not an object")
	}
	route := object(cfg["route"])
	if route == nil {
		route = obj{}
		cfg["route"] = route
	}
	dns := object(cfg["dns"])
	resolver := str(dns["final"])
	for _, entry := range array(dns["servers"]) {
		tag := str(object(entry)["tag"])
		if tag == "dns-direct" {
			resolver = tag
			break
		}
		if resolver == "" && tag != "dns-block" {
			resolver = tag
		}
	}
	blocked := map[string]string{}
	outbounds := []any{}
	for _, entry := range array(cfg["outbounds"]) {
		o := object(entry)
		switch str(o["type"]) {
		case "block", "dns":
			blocked[str(o["tag"])] = str(o["type"])
			continue
		}
		if s := strategy(take(o, "domain_strategy")); s != "" && resolver != "" && o["domain_resolver"] == nil {
			o["domain_resolver"] = obj{"server": resolver, "strategy": s}
		}
		outbounds = append(outbounds, o)
	}
	cfg["outbounds"] = outbounds
	defaultBlock := str(route["final"]) == "block"
	if defaultBlock {
		// A catch-all action replaces the removed block outbound.
		delete(route, "final")
	}

	sniff := []any{}
	for _, entry := range array(cfg["inbounds"]) {
		o := object(entry)
		tag := str(o["tag"])
		if enabled(take(o, "sniff")) && tag != "" {
			action := obj{"inbound": tag, "action": "sniff"}
			if d := take(o, "sniff_timeout"); d != nil {
				action["timeout"] = d
			}
			sniff = append(sniff, action)
		} else {
			delete(o, "sniff_timeout")
		}
		delete(o, "sniff_override_destination")
		if s := strategy(take(o, "domain_strategy")); s != "" && tag != "" {
			sniff = append(sniff, obj{"inbound": tag, "action": "resolve", "strategy": s})
		}
		if str(o["type"]) == "tun" {
			for modern, old := range map[string][]string{"address": {"inet4_address", "inet6_address"}, "route_address": {"inet4_route_address", "inet6_route_address"}, "route_exclude_address": {"inet4_route_exclude_address", "inet6_route_exclude_address"}} {
				a := array(o[modern])
				if s := str(o[modern]); s != "" {
					a = []any{s}
				}
				for _, key := range old {
					x := take(o, key)
					if s := str(x); s != "" {
						a = append(a, s)
					} else {
						a = append(a, array(x)...)
					}
				}
				if len(a) > 0 {
					o[modern] = a
				}
			}
		}
	}
	delete(route, "geoip")
	delete(route, "geosite")
	rs := array(route["rule_set"])
	known := map[string]bool{}
	for _, v := range rs {
		known[str(object(v)["tag"])] = true
	}
	addGeo := func(kind, code string) (string, error) {
		if !geoCode.MatchString(code) {
			return "", fmt.Errorf("unsupported legacy %s code %q; use a native rule-set", kind, code)
		}
		code = strings.ToLower(code)
		tag := kind + "-" + code
		if !known[tag] {
			repo := "SagerNet/sing-" + kind
			r := obj{"type": "remote", "tag": tag, "format": "binary", "url": "https://raw.githubusercontent.com/" + repo + "/rule-set/" + tag + ".srs"}
			rs = append(rs, r)
			known[tag] = true
		}
		return tag, nil
	}
	migrateRules := func(values []any, isDNS bool, dnsStrategies map[string]string) ([]any, error) {
		result := []any{}
		for _, v := range values {
			r := object(v)
			if r == nil {
				return nil, fmt.Errorf("routing rule must be an object")
			}
			var familyFilter int
			if !isDNS {
				switch blocked[str(r["outbound"])] {
				case "block":
					delete(r, "outbound")
					r["action"] = "reject"
				case "dns":
					delete(r, "outbound")
					r["action"] = "hijack-dns"
				}
			} else {
				if str(r["outbound"]) == "any" {
					continue
				}
				if str(r["server"]) == "dns-block" {
					delete(r, "server")
					r["action"] = "predefined"
					r["rcode"] = "NOERROR"
				} else if st := dnsStrategies[str(r["server"])]; r["strategy"] == nil {
					// Mixing a legacy per-rule strategy with query_type is rejected by 1.14.
					// The "only" modes can instead return empty answers for the other family.
					switch st {
					case "ipv4_only":
						familyFilter = 28 // AAAA
					case "ipv6_only":
						familyFilter = 1 // A
					}
				}
			}
			var extra []any
			for _, kind := range []string{"geoip", "geosite"} {
				x := take(r, kind)
				codes := array(x)
				if c := str(x); c != "" {
					codes = []any{c}
				}
				var tags []any
				for _, v := range codes {
					if kind == "geoip" && str(v) == "private" {
						extra = append(extra, obj{"ip_is_private": true})
						continue
					}
					tag, err := addGeo(kind, str(v))
					if err != nil {
						return nil, err
					}
					tags = append(tags, tag)
				}
				if len(tags) > 0 {
					extra = append(extra, obj{"rule_set": tags})
				}
			}
			if len(extra) > 0 {
				// Preserve OR between the legacy generated IP/domain alternatives,
				// and AND against any remaining conditions such as inbound.
				base := obj{}
				for _, key := range []string{"ip_cidr", "domain", "domain_suffix", "domain_keyword", "domain_regex"} {
					old := take(r, key)
					if str(old) != "" || len(array(old)) > 0 {
						base[key] = old
					}
				}
				if len(base) > 0 {
					extra = append([]any{base}, extra...)
				}
				parts := []any{}
				action := obj{"type": "logical", "mode": "and"}
				for _, key := range []string{"outbound", "action", "server", "rcode", "strategy"} {
					if x := take(r, key); x != nil {
						action[key] = x
					}
				}
				if len(r) > 0 {
					parts = append(parts, r)
				}
				if len(extra) == 1 {
					parts = append(parts, extra[0])
				} else {
					parts = append(parts, obj{"type": "logical", "mode": "or", "rules": extra})
				}
				action["rules"] = parts
				r = action
			}
			if familyFilter != 0 {
				condition := obj{}
				for k, v := range r {
					switch k {
					case "action", "server", "strategy", "disable_cache", "rewrite_ttl", "client_subnet":
					default:
						condition[k] = v
					}
				}
				if len(condition) == 0 {
					result = append(result, obj{"query_type": familyFilter, "action": "predefined", "rcode": "NOERROR"})
				} else {
					result = append(result, obj{
						"type": "logical", "mode": "and", "action": "predefined", "rcode": "NOERROR",
						"rules": []any{condition, obj{"query_type": familyFilter}},
					})
				}
			}
			result = append(result, r)
		}
		return result, nil
	}
	if dns != nil {
		fake := object(take(dns, "fakeip"))
		delete(dns, "independent_cache")
		servers := []any{}
		dnsStrategies := map[string]string{}
		hasDirect, nativeDNS := false, false
		for _, v := range array(dns["servers"]) {
			o := object(v)
			tag := str(o["tag"])
			if tag == "dns-block" && str(o["address"]) == "rcode://success" {
				continue
			}
			if str(o["type"]) != "" {
				nativeDNS = true
			}
			dnsStrategies[tag] = strategy(o["strategy"])
			out, err := dnsServer(o, "dns-local")
			if err != nil {
				return err
			}
			if str(out["type"]) == "fakeip" {
				for _, k := range []string{"inet4_range", "inet6_range"} {
					if x := fake[k]; x != nil {
						out[k] = x
					}
				}
			}
			if tag == "dns-direct" {
				hasDirect = true
			}
			servers = append(servers, out)
		}
		dns["servers"] = servers
		if dns["final"] == nil && len(servers) > 0 && !nativeDNS {
			dns["final"] = object(servers[0])["tag"]
		}
		if route["default_domain_resolver"] == nil && hasDirect {
			dr := obj{"server": "dns-direct"}
			if s := dnsStrategies["dns-direct"]; s != "" {
				dr["strategy"] = s
			}
			route["default_domain_resolver"] = dr
		}
		if !nativeDNS && len(servers) > 0 && str(dns["final"]) != "" {
			if st := dnsStrategies[str(dns["final"])]; st != "" {
				dns["strategy"] = st
			}
		}
		rr, err := migrateRules(array(dns["rules"]), true, dnsStrategies)
		if err != nil {
			return err
		}
		dns["rules"] = rr
	}
	rr, err := migrateRules(array(route["rules"]), false, nil)
	if err != nil {
		return err
	}
	if defaultBlock {
		rr = append(rr, obj{"action": "reject"})
	}
	route["rules"] = append(sniff, rr...)
	if len(rs) > 0 {
		route["rule_set"] = rs
		exp := object(cfg["experimental"])
		if exp == nil {
			exp = obj{}
			cfg["experimental"] = exp
		}
		if exp["cache_file"] == nil {
			exp["cache_file"] = obj{"enabled": true}
		}
	}
	return nil
}
