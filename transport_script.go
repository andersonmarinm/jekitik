package main

import (
	"fmt"
	"strings"
)

func transportScript(c onboardingConfig) string {
	if c.Manual || validateOnboarding(c) != nil {
		return ""
	}
	protocol := protocolName(c)
	service, policy := protocol, "read,api"
	if protocol == "ssh" {
		policy = "read,ssh"
	}
	if protocol != "api" && protocol != "api-ssl" && protocol != "ssh" {
		return ""
	}
	user, group := restUsername(c), restUsername(c)+"-read"
	var body strings.Builder
	fmt.Fprintf(&body, "{\n  :local source %s;\n  :local svc [/ip/service/find where name=\"%s\" and dynamic=no];\n", c.Source, service)
	fmt.Fprintf(&body, "  :if ([:len $svc] != 1) do={ :error \"Jekitik: servico %s nao localizado\"; }\n", service)
	fmt.Fprintf(&body, "  :if (([/ip/service/get $svc disabled] = true) || ([/ip/service/get $svc port] != %d)) do={ :error \"Jekitik: habilite/revise o servico e porta separadamente; nenhuma alteracao realizada\"; }\n", c.Port)
	body.WriteString("  :local allowed;\n  :onerror e in={ :set allowed [/ip/service/get $svc available-from]; } do={ :set allowed [/ip/service/get $svc address]; }\n")
	if protocol == "api" {
		body.WriteString("  :if ([:len $allowed] = 0) do={ :error \"Jekitik: restrinja a API sem TLS ao segmento privado isolado; revise firewall antes de continuar\"; }\n  :foreach prefix in=$allowed do={ :if (([:tostr $prefix] = \"0.0.0.0/0\") || ([:tostr $prefix] = \"::/0\")) do={ :error \"Jekitik: origem irrestrita na API; revise firewall e isolamento\"; }; }\n")
	}
	body.WriteString("  :if ([:len $allowed] > 0) do={ :local permitted false; :foreach prefix in=$allowed do={ :if ($source in $prefix) do={ :set permitted true; } }; :if (!$permitted) do={ :error \"Jekitik: origem nao permitida no servico; revise separadamente\"; }; }\n")
	if protocol == "api-ssl" {
		body.WriteString("  :local cert [/ip/service/get $svc certificate];\n  :if (($cert = \"\") || ($cert = \"none\")) do={ :error \"Jekitik: API-SSL exige certificado confiavel\"; }\n")
		body.WriteString("  :local api [/ip/service/find where name=\"api\" and dynamic=no];\n  :if ([:len $api] != 1) do={ :error \"Jekitik: confira API TCP\"; }\n  :if ([/ip/service/get $api disabled] = false) do={ :local origins; :onerror e in={ :set origins [/ip/service/get $api available-from]; } do={ :set origins [/ip/service/get $api address]; }; :if ([:len $origins] = 0) do={ :error \"Jekitik: API sem TLS sem restricao; revise separadamente\"; }; :foreach prefix in=$origins do={ :if ($source in $prefix) do={ :error \"Jekitik: origem acessa API sem TLS; revise separadamente\"; }; }; }\n")
	}
	fmt.Fprintf(&body, "  :if (([:len [/user/find where name=\"%s\"]] > 0) || ([:len [/user/group/find where name=\"%s\"]] > 0)) do={ :error \"Jekitik: conta ou grupo existente; nao sobrescrito. Teste a conexao se ja executou.\"; }\n", user, group)
	if protocol == "ssh" {
		pub, e := sshPublicKey(c.PrivateKey)
		if e != nil || !strings.HasPrefix(pub, "ssh-ed25519 ") || strings.ContainsAny(pub, "\"\\\r\n") {
			return ""
		}
		// The randomly generated router password is never returned to the portal.
		body.WriteString("  :local unusedPassword [:rndstr length=64 from=\"0123456789abcdef\"];\n")
		fmt.Fprintf(&body, "  :local createdGroup [/user/group/add name=\"%s\" policy=%s];\n", group, policy)
		fmt.Fprintf(&body, "  :local createdUser;\n  :onerror failure in={ :set createdUser [/user/add name=\"%s\" group=\"%s\" address=($source . \"/32\") disabled=yes password=$unusedPassword comment=\"Jekitik SSH read-only\"]; /user/ssh-keys/add user=\"%s\" key=\"%s\"; /user/enable $createdUser; } do={ :if ([:typeof $createdUser] = \"id\") do={ /user/remove $createdUser; }; /user/group/remove $createdGroup; :error \"Jekitik: falha ao criar conta/chave; confira estado\"; }\n", user, group, user, pub)
	} else {
		if !secretPattern.MatchString(c.Password) {
			return ""
		}
		fmt.Fprintf(&body, "  :local createdGroup [/user/group/add name=\"%s\" policy=%s];\n", group, policy)
		fmt.Fprintf(&body, "  :onerror failure in={ /user/add name=\"%s\" group=\"%s\" address=($source . \"/32\") password=\"%s\" comment=\"Jekitik API read-only\"; } do={ /user/group/remove $createdGroup; :error \"Jekitik: falha ao criar conta\"; }\n", user, group, c.Password)
	}
	body.WriteString("  :put \"Jekitik: conta criada. Volte ao portal e teste a conexao.\";\n}")
	return body.String()
}
