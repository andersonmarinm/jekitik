package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

const dnsMaxDomains = 10000
const dnsHistoryLimit = 30

type dnsApp struct {
	Name     string
	Category string
	Domains  []string
}

var dnsCatalog = []dnsApp{
	{"YouTube", "Streaming de vídeo", []string{"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com"}},
	{"Instagram", "Redes sociais", []string{"instagram.com", "cdninstagram.com"}},
	{"Facebook", "Redes sociais", []string{"facebook.com", "fbcdn.net"}},
	{"WhatsApp", "Mensageria", []string{"whatsapp.com", "whatsapp.net"}},
	{"TikTok", "Redes sociais", []string{"tiktok.com", "tiktokcdn.com"}},
	{"Netflix", "Streaming de vídeo", []string{"netflix.com", "nflxvideo.net"}},
	{"Spotify", "Streaming de música", []string{"spotify.com", "scdn.co"}},
	{"Google", "Produtividade", []string{"google.com", "google.com.br"}},
	{"Microsoft", "Produtividade", []string{"microsoft.com", "office.com"}},
	{"Teams", "Produtividade", []string{"teams.microsoft.com"}},
	{"Zoom", "Produtividade", []string{"zoom.us"}},
	{"Telegram", "Mensageria", []string{"telegram.org", "t.me"}},
	{"Discord", "Mensageria", []string{"discord.com", "discord.gg"}},
	{"X", "Redes sociais", []string{"x.com", "twitter.com", "twimg.com"}},
	{"Twitch", "Streaming de vídeo", []string{"twitch.tv"}},
	{"Steam", "Jogos", []string{"steampowered.com", "steamcommunity.com"}},
	{"Roblox", "Jogos", []string{"roblox.com"}},
	{"ChatGPT", "Inteligência artificial", []string{"chatgpt.com", "openai.com"}},
	{"Prime Video", "Streaming de vídeo", []string{"primevideo.com"}},
	{"Disney+", "Streaming de vídeo", []string{"disneyplus.com"}},
	{"Globoplay", "Streaming de vídeo", []string{"globoplay.globo.com"}},
	{"Amazon", "Comércio eletrônico", []string{"amazon.com", "amazon.com.br"}},
	{"Mercado Livre", "Comércio eletrônico", []string{"mercadolivre.com.br"}},
	{"Gmail", "Webmail", []string{"mail.google.com"}},
	{"Outlook.com", "Webmail", []string{"outlook.com", "outlook.live.com"}},
	{"Google Drive", "Armazenamento em nuvem", []string{"drive.google.com"}},
	{"OneDrive", "Armazenamento em nuvem", []string{"onedrive.live.com", "onedrive.com"}},
	{"Dropbox", "Armazenamento em nuvem", []string{"dropbox.com", "dropboxapi.com"}},
	{"Gemini", "Inteligência artificial", []string{"gemini.google.com"}},
	{"Microsoft Copilot", "Inteligência artificial", []string{"copilot.microsoft.com"}},
	{"Epic Games / Fortnite", "Jogos", []string{"epicgames.com", "fortnite.com"}},
	{"Reddit", "Redes sociais", []string{"reddit.com", "redd.it"}},
	{"LinkedIn", "Redes sociais", []string{"linkedin.com", "licdn.com"}},
	{"Pinterest", "Redes sociais", []string{"pinterest.com", "pinimg.com"}},
	{"Apple iCloud", "Armazenamento em nuvem", []string{"icloud.com"}},
}
var dnsCategories = []string{"Redes sociais", "Streaming de vídeo", "Streaming de música", "Mensageria", "Jogos", "Inteligência artificial", "Educação", "Produtividade", "Comércio eletrônico", "Notícias", "Serviços financeiros", "Publicidade", "Rastreamento", "Conteúdo adulto", "Apostas e jogos de azar", "Malware", "Phishing", "Serviços de anonimização", "VPN e Proxy", "Armazenamento em nuvem", "Atualizações de sistemas", "Serviços essenciais", "Webmail", "Downloads e compartilhamento de arquivos", "Torrent e P2P", "DNS criptografado", "Mineração de criptomoedas", "Não classificados"}

type dnsDomain struct {
	Domain   string
	App      string
	Category string
}
type dnsRule struct {
	Kind     string
	Target   string
	Decision string
}
type dnsSnapshot struct {
	ID       int64
	Observed int64
	Count    int
}

func normalizeDomain(s string) (string, error) {
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(s) == 0 || len(s) > 253 || net.ParseIP(s) != nil {
		return "", errors.New("domínio inválido")
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 {
		return "", errors.New("informe nome DNS completo")
	}
	for _, p := range parts {
		if len(p) == 0 || len(p) > 63 || p[0] == '-' || p[len(p)-1] == '-' {
			return "", errors.New("rótulo DNS inválido")
		}
		for _, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return "", errors.New("use domínio ASCII ou punycode")
			}
		}
	}
	return s, nil
}
func domainWithin(domain, suffix string) bool {
	return domain == suffix || strings.HasSuffix(domain, "."+suffix)
}
func classifyDomain(s string) dnsDomain {
	result := dnsDomain{Domain: s, Category: "Não classificados"}
	best := 0
	for _, a := range dnsCatalog {
		for _, d := range a.Domains {
			if len(d) > best && domainWithin(s, d) {
				best = len(d)
				result.App = a.Name
				result.Category = a.Category
			}
		}
	}
	return result
}
func cacheDomains(rows []map[string]string) ([]dnsDomain, error) {
	seen := map[string]bool{}
	for _, r := range rows {
		d, e := normalizeDomain(r["name"])
		if e != nil {
			continue
		}
		seen[d] = true
		if len(seen) > dnsMaxDomains {
			return nil, errors.New("cache excede limite")
		}
	}
	result := make([]dnsDomain, 0, len(seen))
	for d := range seen {
		result = append(result, classifyDomain(d))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Domain < result[j].Domain })
	return result, nil
}
func validRule(r dnsRule) (dnsRule, error) {
	if r.Decision != "allow" && r.Decision != "block" && r.Decision != "delete" {
		return r, errors.New("decisão inválida")
	}
	switch r.Kind {
	case "domain", "suffix":
		d, e := normalizeDomain(r.Target)
		if e != nil {
			return r, e
		}
		r.Target = d
	case "app":
		for _, a := range dnsCatalog {
			if r.Target == a.Name {
				return r, nil
			}
		}
		return r, errors.New("aplicativo desconhecido")
	case "category":
		for _, c := range dnsCategories {
			if r.Target == c {
				return r, nil
			}
		}
		return r, errors.New("categoria desconhecida")
	default:
		return r, errors.New("tipo inválido")
	}
	return r, nil
}
func evaluateDNS(d dnsDomain, rules []dnsRule) (string, []dnsRule) {
	matches := []dnsRule{}
	for _, r := range rules {
		if (r.Kind == "domain" && r.Target == d.Domain) || (r.Kind == "suffix" && domainWithin(d.Domain, r.Target)) || (r.Kind == "app" && r.Target == d.App) || (r.Kind == "category" && r.Target == d.Category) {
			matches = append(matches, r)
		}
	}
	if winner, ok := winningDNSRule(matches); ok {
		return winner.Decision, matches
	}
	return "allow", matches
}
func getDNSRules(ctx context.Context, db *sql.DB) ([]dnsRule, error) {
	rows, e := db.QueryContext(ctx, "SELECT kind,target,decision FROM dns_rules ORDER BY kind,target")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	rules := []dnsRule{}
	for rows.Next() {
		var r dnsRule
		if e = rows.Scan(&r.Kind, &r.Target, &r.Decision); e != nil {
			return nil, e
		}
		rules = append(rules, r)
	}
	return rules, rows.Err()
}
func dnsError(w http.ResponseWriter) {
	respond(w, 500, map[string]string{"error": "Armazenamento DNS indisponível."})
}
func dnsInput(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]string{"error": "Parâmetros DNS inválidos."})
		return false
	}
	return true
}
func (a *application) dnsOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// Remove expired snapshots whenever accessed; bounded by retention and sample count.
	if _, e := a.db.ExecContext(ctx, "DELETE FROM dns_snapshots WHERE observed < ?", time.Now().Add(-7*24*time.Hour).Unix()); e != nil {
		dnsError(w)
		return
	}
	rows, e := a.db.QueryContext(ctx, "SELECT id,observed,domains FROM dns_snapshots ORDER BY id DESC LIMIT 30")
	if e != nil {
		dnsError(w)
		return
	}
	history := []dnsSnapshot{}
	domains := []dnsDomain{}
	var latest *dnsSnapshot
	for rows.Next() {
		var s dnsSnapshot
		var raw string
		var ds []dnsDomain
		if rows.Scan(&s.ID, &s.Observed, &raw) != nil || json.Unmarshal([]byte(raw), &ds) != nil {
			rows.Close()
			dnsError(w)
			return
		}
		s.Count = len(ds)
		if latest == nil {
			copy := s
			latest = &copy
			domains = ds
		}
		history = append(history, s)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		dnsError(w)
		return
	}
	rules, e := getDNSRules(ctx, a.db)
	if e != nil {
		dnsError(w)
		return
	}
	respond(w, 200, map[string]any{"source": "cache", "latest": latest, "domains": domains, "history": history, "rules": rules, "catalog": dnsCatalog, "categories": dnsCategories, "queries": nil, "allowedQueries": nil, "blockedQueries": nil, "deviceAttribution": nil, "mode": "dry-run"})
}
func (a *application) dnsCollect(w http.ResponseWriter, r *http.Request) {
	var in struct{ Confirm bool }
	if !dnsInput(w, r, &in) {
		return
	}
	if !in.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme a coleta de nomes DNS da rede."})
		return
	}
	if a.router == nil {
		respond(w, 503, map[string]string{"error": "RouterOS não configurado."})
		return
	}
	ctx := r.Context()
	// A single explicitly requested read-only snapshot. No cache flush or query logging.
	rows, e := a.router.read(ctx, "/rest/ip/dns/cache", "name")
	if e != nil {
		respond(w, 502, map[string]string{"error": "Cache DNS indisponível neste protocolo/roteador; histórico preservado."})
		return
	}
	domains, e := cacheDomains(rows)
	if e != nil {
		respond(w, 413, map[string]string{"error": "Cache acima do limite; nenhuma amostra foi salva."})
		return
	}
	raw, e := json.Marshal(domains)
	if e != nil || len(raw) > 2<<20 {
		respond(w, 413, map[string]string{"error": "Amostra DNS acima do limite."})
		return
	}
	tx, e := a.db.BeginTx(ctx, nil)
	if e != nil {
		dnsError(w)
		return
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "INSERT INTO dns_snapshots(observed,domains) VALUES(?,?)", time.Now().Unix(), string(raw)); e != nil {
		dnsError(w)
		return
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM dns_snapshots WHERE observed < ? OR id NOT IN (SELECT id FROM dns_snapshots ORDER BY id DESC LIMIT 30)", time.Now().Add(-7*24*time.Hour).Unix()); e != nil {
		dnsError(w)
		return
	}
	if tx.Commit() != nil {
		dnsError(w)
		return
	}
	respond(w, 200, map[string]any{"count": len(domains), "source": "cache"})
}
func (a *application) dnsRuleChange(w http.ResponseWriter, r *http.Request) {
	var input struct {
		dnsRule
		Confirm          bool
		PreviousTarget   string
		ExpectedDecision string
		ManualCreate     bool
	}
	if !dnsInput(w, r, &input) {
		return
	}
	if a.resolver != nil {
		a.resolver.mu.Lock()
		defer a.resolver.mu.Unlock()
		if st := a.resolver.current.Load(); st != nil && st.Config.Mode == "filter" && !input.Confirm {
			respond(w, 409, map[string]string{"error": "Filtragem ativa: confirme a mudança efetiva no resolvedor."})
			return
		}
	}
	rule, e := validRule(input.dnsRule)
	if e != nil {
		respond(w, 400, map[string]string{"error": e.Error()})
		return
	}
	previousTarget := ""
	if input.PreviousTarget != "" || input.ManualCreate || input.ExpectedDecision != "" {
		if rule.Kind != "domain" || (input.ManualCreate && (input.PreviousTarget != "" || input.ExpectedDecision != "" || rule.Decision == "delete")) {
			respond(w, 400, map[string]string{"error": "Filtro inválido."})
			return
		}
		if !input.ManualCreate {
			previousTarget, e = normalizeDomain(input.PreviousTarget)
			if e != nil || (input.ExpectedDecision != "allow" && input.ExpectedDecision != "block") || (rule.Decision == "delete" && previousTarget != rule.Target) {
				respond(w, 400, map[string]string{"error": "Filtro inválido."})
				return
			}
		}
	}
	ctx := r.Context()
	actor := a.username(r)
	modeAudit := "dry-run"
	if a.resolver != nil {
		if st := a.resolver.current.Load(); st != nil && a.resolver.live.Load() {
			modeAudit = st.Config.Mode
		}
	}
	tx, e := a.db.BeginTx(ctx, nil)
	if e != nil {
		dnsError(w)
		return
	}
	defer tx.Rollback()
	prior := ""
	e = tx.QueryRowContext(ctx, "SELECT decision FROM dns_rules WHERE kind=? AND target=?", rule.Kind, rule.Target).Scan(&prior)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		dnsError(w)
		return
	}
	if input.ManualCreate && prior != "" {
		respond(w, 409, map[string]string{"error": "Já existe uma regra para este domínio.", "code": "dns_manual_conflict"})
		return
	}
	if previousTarget != "" {
		var previousDecision string
		err := tx.QueryRowContext(ctx, "SELECT decision FROM dns_rules WHERE kind='domain' AND target=?", previousTarget).Scan(&previousDecision)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			dnsError(w)
			return
		}
		if previousDecision != input.ExpectedDecision || (previousTarget != rule.Target && prior != "") {
			respond(w, 409, map[string]string{"error": "A regra mudou ou o domínio já existe. Atualize a lista.", "code": "dns_manual_conflict"})
			return
		}
		if previousTarget != rule.Target {
			if _, e = tx.ExecContext(ctx, "DELETE FROM dns_rules WHERE kind='domain' AND target=?", previousTarget); e != nil {
				dnsError(w)
				return
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO dns_audit(created,actor,action,kind,target,prior,desired) VALUES(?,?,?,?,?,?,?)", time.Now().Unix(), actor, modeAudit, "domain", previousTarget, previousDecision, "delete"); e != nil {
				dnsError(w)
				return
			}
		}
	}
	if rule.Decision == "delete" {
		_, e = tx.ExecContext(ctx, "DELETE FROM dns_rules WHERE kind=? AND target=?", rule.Kind, rule.Target)
	} else {
		var count int
		if tx.QueryRowContext(ctx, "SELECT count(*) FROM dns_rules").Scan(&count) != nil {
			dnsError(w)
			return
		}
		if count >= 1000 && prior == "" {
			respond(w, 409, map[string]string{"error": "Limite de 1000 regras locais."})
			return
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO dns_rules(kind,target,decision) VALUES(?,?,?) ON CONFLICT(kind,target) DO UPDATE SET decision=excluded.decision", rule.Kind, rule.Target, rule.Decision)
	}
	if e != nil {
		dnsError(w)
		return
	}
	if _, e = tx.ExecContext(ctx, "INSERT INTO dns_audit(created,actor,action,kind,target,prior,desired) VALUES(?,?,?,?,?,?,?)", time.Now().Unix(), actor, modeAudit, rule.Kind, rule.Target, prior, rule.Decision); e != nil {
		dnsError(w)
		return
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM dns_audit WHERE id NOT IN (SELECT id FROM dns_audit ORDER BY id DESC LIMIT 1000)"); e != nil || tx.Commit() != nil {
		dnsError(w)
		return
	}
	if a.resolver != nil {
		if e := a.resolver.refreshRulesLocked(ctx); e != nil {
			respond(w, 500, map[string]string{"error": "Regra salva, mas a atualização do resolvedor falhou. Resolução suspensa até corrigir."})
			return
		}
	}
	mode := "dry-run"
	if a.resolver != nil {
		if st := a.resolver.current.Load(); st != nil && st.Config.Mode == "filter" && a.resolver.live.Load() {
			mode = "filter"
		}
	}
	respond(w, 200, map[string]any{"saved": true, "mode": mode})
}
func (a *application) dnsSimulate(w http.ResponseWriter, r *http.Request) {
	var in struct{ Domain string }
	if !dnsInput(w, r, &in) {
		return
	}
	d, e := normalizeDomain(in.Domain)
	if e != nil {
		respond(w, 400, map[string]string{"error": e.Error()})
		return
	}
	rules, e := getDNSRules(r.Context(), a.db)
	if e != nil {
		dnsError(w)
		return
	}
	domain := classifyDomain(d)
	decision, matches := evaluateDNS(domain, rules)
	if a.resolver != nil {
		if st := a.resolver.current.Load(); st != nil {
			domain = st.classify(d)
			matches = st.matches(domain, rules)
			decision = "allow"
			if winner, ok := winningDNSRule(matches); ok {
				decision = winner.Decision
			}
		}
	}
	respond(w, 200, map[string]any{"domain": domain, "decision": decision, "matches": matches, "mode": "dry-run", "applied": false, "conflict": len(matches) > 1})
}
func (a *application) dnsClear(w http.ResponseWriter, r *http.Request) {
	var in struct{ Confirm bool }
	if !dnsInput(w, r, &in) {
		return
	}
	if !in.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme a exclusão do histórico DNS."})
		return
	}
	if _, e := a.db.ExecContext(r.Context(), "DELETE FROM dns_snapshots"); e != nil {
		dnsError(w)
		return
	}
	respond(w, 200, map[string]bool{"cleared": true})
}
