package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
)

type runtimeConfig struct {
	Server                 config.Server
	DSN, Listen, PublicURL string
}

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
func readConfig(env func(string) string) (runtimeConfig, error) {
	var r runtimeConfig
	r.Listen = env("STARTER_LISTEN")
	if r.Listen == "" {
		r.Listen = "127.0.0.1:8080"
	}
	host, port, err := net.SplitHostPort(r.Listen)
	if err != nil || port == "" {
		return r, fmt.Errorf("invalid STARTER_LISTEN")
	}
	r.PublicURL = env("STARTER_PUBLIC_URL")
	public, err := url.Parse(r.PublicURL)
	if err != nil || public.Hostname() == "" || public.User != nil || public.Path != "" || public.RawQuery != "" || public.Fragment != "" {
		return r, fmt.Errorf("STARTER_PUBLIC_URL must be an absolute origin without trailing slash")
	}
	r.DSN = env("STARTER_DATABASE_DSN")
	db, err := url.Parse(r.DSN)
	if err != nil || (db.Scheme != "postgres" && db.Scheme != "postgresql") || db.Hostname() == "" || db.Path == "" || db.Fragment != "" {
		return r, fmt.Errorf("STARTER_DATABASE_DSN must be a PostgreSQL URL")
	}
	q, err := url.ParseQuery(db.RawQuery)
	if err != nil {
		return r, fmt.Errorf("invalid database URL query")
	}
	for _, v := range q {
		if len(v) != 1 {
			return r, fmt.Errorf("duplicate database URL option")
		}
	}
	test := env("STARTER_LOOPBACK_TEST")
	if test != "" && test != "1" {
		return r, fmt.Errorf("invalid loopback test flag")
	}
	if test == "1" {
		if !loopback(host) || !loopback(public.Hostname()) || !loopback(db.Hostname()) || public.Scheme != "http" || q.Get("sslmode") != "disable" {
			return r, fmt.Errorf("loopback test requires loopback listen/public/database, HTTP and sslmode=disable")
		}
	} else if public.Scheme != "https" || q.Get("sslmode") != "verify-full" {
		return r, fmt.Errorf("production requires HTTPS public origin and database sslmode=verify-full")
	}
	// libpq overrides may redirect the actual connection outside validated hosts or disable TLS.
	for k := range q {
		switch k {
		case "sslmode", "sslrootcert", "sslcert", "sslkey", "connect_timeout", "application_name":
		default:
			return r, fmt.Errorf("unapproved database URL option")
		}
	}
	q.Set("connect_timeout", "5")
	q.Set("application_name", "starterd")
	db.RawQuery = q.Encode()
	r.DSN = db.String()
	key, ops := env("STARTER_JWT_KEY"), env("STARTER_OBSERVE_TOKEN")
	if len(key) < 32 || len(key) > 256 || len(ops) < 32 || len(ops) > 256 || key == ops {
		return r, fmt.Errorf("independent JWT and observe secrets of 32..256 bytes are required")
	}
	r.Server = config.Server{System: config.System{DbType: "pgsql", RouterPrefix: "/api", DisableAutoMigrate: true}, JWT: config.JWT{SigningKey: key, Issuer: r.PublicURL, ExpiresTime: "1h", BufferTime: "0s"}, Captcha: config.Captcha{KeyLong: 6, ImgWidth: 240, ImgHeight: 80, OpenCaptcha: 5, OpenCaptchaTimeOut: 900}, Starter: config.Starter{Environment: "production", Projects: true, LegacySchemaCheck: true, Operations: true, ObserveTokenEnv: "STARTER_OBSERVE_TOKEN", HeaderOnly: true, WebUI: true, Customers: true, Attachments: true, MemberManagement: true, Modules: []string{"workorders", "stockreservation"}}}
	if proxies := env("STARTER_TRUSTED_PROXIES"); proxies != "" {
		for _, cidr := range strings.Split(proxies, ",") {
			if _, _, err := net.ParseCIDR(cidr); err != nil {
				return r, fmt.Errorf("trusted proxies must be explicit CIDRs")
			}
			r.Server.Starter.TrustedProxies = append(r.Server.Starter.TrustedProxies, cidr)
		}
	}
	if file := env("STARTER_OIDC_CONFIG"); file != "" {
		f, err := os.Open(file)
		if err != nil {
			return r, fmt.Errorf("OIDC config unavailable")
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, 32769))
		if err != nil || len(data) > 32768 {
			return r, fmt.Errorf("OIDC config exceeds 32 KiB")
		}
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.DisallowUnknownFields()
		if err = dec.Decode(&r.Server.Starter.OIDC); err != nil {
			return r, fmt.Errorf("invalid OIDC config")
		}
		if dec.Decode(new(any)) != io.EOF {
			return r, fmt.Errorf("invalid OIDC config trailing content")
		}
		r.Server.Starter.OIDC.PublicBaseURL = r.PublicURL + "/api"
	}
	if err = r.Server.ValidateStarter(); err != nil {
		return r, err
	}
	return r, nil
}
