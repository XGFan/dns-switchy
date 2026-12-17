package resolver

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"io"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"dns-switchy/config"

	"github.com/AdguardTeam/dnscrypt"
	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
	"github.com/quic-go/quic-go/http3"
)

// 测试服务器证书上的主机名。.test 是保留域名，公网解析不到，查询能成功就说明
// 走的是 serverIP 引导，而不是系统 DNS。
const protocolTestHost = "dns.test"

// TestCreateUpStream_encryptedProtocols 在本机起各协议的测试服务器，用和配置文件
// 同样的 url + serverIP 建上游并真实查询一次。每个服务器应答不同的 IP，
// 拿到对应 IP 就说明查询确实走了该协议，而不是被别的传输兜住。
func TestCreateUpStream_encryptedProtocols(t *testing.T) {
	serverTLS, roots := newProtocolTestTLS(t)
	prevRoots := upstreamRootCAs
	upstreamRootCAs = roots
	t.Cleanup(func() { upstreamRootCAs = prevRoots })

	tests := []struct {
		name   string
		url    string
		wantIP string
	}{
		{"DoT", "tls://" + hostPort(startDoTServer(t, serverTLS, "192.0.2.1")), "192.0.2.1"},
		{"DoQ", "quic://" + hostPort(startDoQServer(t, serverTLS, "192.0.2.2")), "192.0.2.2"},
		{"DoH", "https://" + hostPort(startDoHServer(t, serverTLS, "192.0.2.3")) + "/dns-query", "192.0.2.3"},
		{"DoH3", "h3://" + hostPort(startDoH3Server(t, serverTLS, "192.0.2.4")) + "/dns-query", "192.0.2.4"},
		{"DNSCrypt", startDNSCryptServer(t, "192.0.2.5"), "192.0.2.5"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			up, err := createUpStream(config.UpstreamConfig{
				Url: tc.url,
				Config: config.DnsConfig{
					ServerIP: []net.IP{net.IPv4(127, 0, 0, 1)},
					Timeout:  5 * time.Second,
				},
			})
			if err != nil {
				t.Fatalf("createUpStream(%q): %v", tc.url, err)
			}
			t.Cleanup(func() { _ = up.Close() })

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			resp, err := up.Exchange(ctx, newForwardTestMsg("example.com"))
			if err != nil {
				t.Fatalf("Exchange via %s: %v", tc.url, err)
			}
			if resp.Rcode != dns.RcodeSuccess || len(resp.Answer) != 1 {
				t.Fatalf("got rcode %s with %d answers, want NOERROR with 1 answer", dns.RcodeToString[resp.Rcode], len(resp.Answer))
			}
			a, ok := resp.Answer[0].(*dns.A)
			if !ok || a.A.String() != tc.wantIP {
				t.Fatalf("got answer %v, want A %s", resp.Answer[0], tc.wantIP)
			}
		})
	}
}

// hostPort 把监听地址换成测试主机名 + 端口，连接目标交给 serverIP 引导。
func hostPort(addr net.Addr) string {
	port := netip.MustParseAddrPort(addr.String()).Port()
	return net.JoinHostPort(protocolTestHost, strconv.Itoa(int(port)))
}

// newProtocolTestTLS 生成 protocolTestHost 的自签证书，返回服务端配置和信任它的根证书池。
func newProtocolTestTLS(t *testing.T) (*tls.Config, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: protocolTestHost},
		DNSNames:              []string{protocolTestHost},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}, roots
}

// answerA 对任何问题都应答一条指向 ip 的 A 记录。
func answerA(req *dns.Msg, ip string) *dns.Msg {
	resp := new(dns.Msg)
	resp.SetReply(req)
	resp.Answer = []dns.RR{&dns.A{
		Hdr: dns.RR_Header{Name: req.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
		A:   net.ParseIP(ip),
	}}
	return resp
}

func startDoTServer(t *testing.T, serverTLS *tls.Config, ip string) net.Addr {
	t.Helper()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", serverTLS)
	if err != nil {
		t.Fatal(err)
	}
	srv := &dns.Server{Listener: ln, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, req *dns.Msg) {
		_ = w.WriteMsg(answerA(req, ip))
	})}
	go func() { _ = srv.ActivateAndServe() }()
	t.Cleanup(func() { _ = srv.Shutdown() })
	return ln.Addr()
}

// startDoQServer 按 RFC 9250 应答：每个双向流上是 2 字节长度前缀 + 一条 DNS 消息。
func startDoQServer(t *testing.T, serverTLS *tls.Config, ip string) net.Addr {
	t.Helper()
	conf := serverTLS.Clone()
	conf.NextProtos = []string{"doq"}
	ln, err := quic.ListenAddr("127.0.0.1:0", conf, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept(context.Background())
			if err != nil {
				return
			}
			go func() {
				for {
					stream, err := conn.AcceptStream(context.Background())
					if err != nil {
						return
					}
					go serveDoQStream(stream, ip)
				}
			}()
		}
	}()
	return ln.Addr()
}

func serveDoQStream(stream *quic.Stream, ip string) {
	defer stream.Close()
	var size uint16
	if err := binary.Read(stream, binary.BigEndian, &size); err != nil {
		return
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(stream, buf); err != nil {
		return
	}
	req := new(dns.Msg)
	if err := req.Unpack(buf); err != nil {
		return
	}
	out, err := answerA(req, ip).Pack()
	if err != nil {
		return
	}
	_, _ = stream.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(out))), out...))
}

// dohHandler 按 RFC 8484 应答：GET 带 ?dns=base64url，POST 带原始报文。
func dohHandler(ip string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf []byte
		var err error
		if r.Method == http.MethodPost {
			buf, err = io.ReadAll(r.Body)
		} else {
			buf, err = base64.RawURLEncoding.DecodeString(r.URL.Query().Get("dns"))
		}
		req := new(dns.Msg)
		if err == nil {
			err = req.Unpack(buf)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		out, err := answerA(req, ip).Pack()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/dns-message")
		_, _ = w.Write(out)
	})
}

func startDoHServer(t *testing.T, serverTLS *tls.Config, ip string) net.Addr {
	t.Helper()
	srv := httptest.NewUnstartedServer(dohHandler(ip))
	srv.TLS = serverTLS.Clone()
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv.Listener.Addr()
}

// startDoH3Server 只监听 UDP，h3:// 上游没有 TCP 可退回，查询成功即走的 HTTP/3。
func startDoH3Server(t *testing.T, serverTLS *tls.Config, ip string) net.Addr {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	srv := &http3.Server{Handler: dohHandler(ip), TLSConfig: http3.ConfigureTLSConfig(serverTLS.Clone())}
	go func() { _ = srv.Serve(conn) }()
	t.Cleanup(func() {
		_ = srv.Close()
		_ = conn.Close()
	})
	return conn.LocalAddr()
}

// startDNSCryptServer 返回指向该服务器的 sdns:// 地址（内含 IP、端口和提供者公钥）。
func startDNSCryptServer(t *testing.T, ip string) string {
	t.Helper()
	rc, err := dnscrypt.GenerateResolverConfig("dns-switchy.test", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := rc.NewCert()
	if err != nil {
		t.Fatal(err)
	}
	srv, err := dnscrypt.NewServer(&dnscrypt.ServerConfig{
		Handler: dnscrypt.HandlerFunc(func(ctx context.Context, rw dnscrypt.ResponseWriter, req *dns.Msg) error {
			return rw.WriteMsg(ctx, answerA(req, ip))
		}),
		ResolverCert: cert,
		Logger:       slog.New(slog.DiscardHandler),
		ProviderName: rc.ProviderName,
		Addr:         netip.MustParseAddrPort("127.0.0.1:0"),
		Proto:        dnscrypt.ProtoUDP,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })
	stamp, err := rc.CreateStamp(srv.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	return stamp.String()
}
