package accesscontrol

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

// RouterLists only manages entries in the dedicated blocked list. It is
// intentionally separate from the read-only client used by the portal.
type RouterLists struct {
	endpoint           url.URL
	client             http.Client
	username, password string
	expires            time.Time
}

func NewRouterLists(origin, username, password string, client http.Client) (*RouterLists, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || username == "" || password == "" {
		return nil, errors.New("origem ou credenciais inválidas")
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &RouterLists{*u, client, username, password, time.Now().Add(5 * time.Minute)}, nil
}

const blockedList = "JEKITIK-BLOCKED"

var ownerID = regexp.MustCompile("^[a-f0-9]{32}$")
var recordID = regexp.MustCompile("^[*][A-Fa-f0-9]+$")

type listRecord struct {
	ID                     string `json:".id"`
	List, Address, Comment string
}

func (r *RouterLists) request(ctx context.Context, method, path string, query url.Values, body map[string]string) ([]byte, error) {
	endpoint := r.endpoint
	endpoint.Path = path
	endpoint.RawQuery = query.Encode()
	var in bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&in).Encode(body); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), &in)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(r.username, r.password)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("RouterOS HTTP %d", res.StatusCode)
	}
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if len(data) > limit {
		return nil, errors.New("resposta de lista excessiva")
	}
	return data, err
}

func (r *RouterLists) records(ctx context.Context, path, owner string) ([]listRecord, error) {
	if !ownerID.MatchString(owner) {
		return nil, errors.New("identidade inválida")
	}
	comment := "jekitik:" + owner
	data, err := r.request(ctx, http.MethodGet, path, url.Values{"list": {blockedList}, "comment": {comment}, ".proplist": {".id,address,list,comment"}}, nil)
	if err != nil {
		return nil, err
	}
	var rows []listRecord
	if json.Unmarshal(data, &rows) != nil || rows == nil {
		return nil, errors.New("lista RouterOS inválida")
	}
	for _, row := range rows {
		if row.List != blockedList || row.Comment != comment || !recordID.MatchString(row.ID) {
			return nil, errors.New("objeto fora do escopo")
		}
	}
	return rows, nil
}

func (r *RouterLists) Addresses(ctx context.Context, owner string) ([]netip.Addr, error) {
	var result []netip.Addr
	for _, path := range []string{"/rest/ip/firewall/address-list", "/rest/ipv6/firewall/address-list"} {
		rows, err := r.records(ctx, path, owner)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			addr, err := netip.ParseAddr(row.Address)
			if err != nil {
				return nil, err
			}
			result = append(result, addr)
		}
	}
	return result, nil
}

func (r *RouterLists) Set(ctx context.Context, owner string, addr netip.Addr, present bool) error {
	if !addr.IsGlobalUnicast() || addr.Is4In6() || addr.Zone() != "" {
		return errors.New("endereço inelegível")
	}
	path := "/rest/ip/firewall/address-list"
	if addr.Is6() {
		path = "/rest/ipv6/firewall/address-list"
	}
	rows, err := r.records(ctx, path, owner)
	if err != nil {
		return err
	}
	found := false
	for _, row := range rows {
		actual, err := netip.ParseAddr(row.Address)
		if err != nil {
			return err
		}
		if actual != addr {
			continue
		}
		found = true
		if !present {
			if _, err := r.request(ctx, http.MethodDelete, path+"/"+row.ID, nil, nil); err != nil {
				return err
			}
		}
	}
	if present && !found {
		seconds := int(time.Until(r.expires) / time.Second)
		if seconds < 1 {
			return errors.New("janela de laboratório expirada")
		}
		_, err = r.request(ctx, http.MethodPut, path, nil, map[string]string{"list": blockedList, "address": addr.String(), "comment": "jekitik:" + owner, "timeout": strconv.Itoa(seconds) + "s"})
	}
	return err
}
