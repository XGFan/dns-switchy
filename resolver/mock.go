package resolver

import (
	"dns-switchy/config"
	"dns-switchy/util"
	"fmt"
	"github.com/miekg/dns"
	"net"
	"strings"
)

type Mock struct {
	NoCache
	util.DomainMatcher
	util.QueryTypeMatcher
	Name   string
	Answer string
}

func (m *Mock) String() string {
	if m.Name != "" {
		return m.Name
	}
	return fmt.Sprintf("Mock(%s,%s,%s)", m.DomainMatcher, m.QueryTypeMatcher, m.Answer)
}

func (m *Mock) Close() {
}

func (m *Mock) Accept(msg *dns.Msg) bool {
	question := msg.Question[0]
	domain := strings.TrimRight(question.Name, ".")
	return m.MatchDomain(domain) && m.MatchQueryType(question.Qtype)
}

func (m *Mock) AcceptNormalized(domain string, qtype uint16) bool {
	var matched bool
	if matcher, ok := m.DomainMatcher.(util.NormalizedDomainMatcher); ok {
		matched = matcher.MatchNormalizedDomain(domain)
	} else {
		matched = m.MatchDomain(domain)
	}
	return matched && m.MatchQueryType(qtype)
}

func (m *Mock) Resolve(msg *dns.Msg) (*dns.Msg, error) {
	question := msg.Question[0]
	var rr dns.RR
	if m.Answer != "" {
		switch question.Qtype {
		case dns.TypeA:
			rr = &dns.A{
				Hdr: dns.RR_Header{Name: question.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 0},
				A:   net.ParseIP(m.Answer),
			}
		case dns.TypeAAAA:
			rr = &dns.AAAA{
				Hdr:  dns.RR_Header{Name: question.Name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 0},
				AAAA: net.ParseIP(m.Answer),
			}
		}
	}
	res := new(dns.Msg)
	res.SetReply(msg)
	res.RecursionAvailable = true
	if rr != nil {
		res.Answer = append(res.Answer, rr)
	}
	return res, nil
}

func NewMock(config *config.MockConfig) (*Mock, error) {
	queryTypeMatcher, err := util.NewQueryTypeMatcher(config.QueryType)
	if err != nil {
		return nil, fmt.Errorf("init query type matcher fail: %w", err)
	}
	domainMatcher, err := util.NewDomainMatcher(config.Rule)
	if err != nil {
		return nil, fmt.Errorf("init domain matcher fail: %w", err)
	}
	return &Mock{
		QueryTypeMatcher: queryTypeMatcher,
		DomainMatcher:    domainMatcher,
		Answer:           config.Answer,
	}, nil
}
