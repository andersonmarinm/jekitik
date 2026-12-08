# Jekitik V1.0 Beta1 - integracao REST via Apps - PREVIA DE BANCADA
# RouterOS 7.26; exige o YAML jekitik-integration-test.yaml em uma instalacao nova.
# Leia deploy/INTEGRATION-SCRIPT.md antes de usar.
# Cole o bloco inteiro. Na primeira execucao, mantenha applyChanges=false.
{
    :local applyChanges false;
    :local routerHost "";
    :local managedInterfaces "";
    :local appName "jekitik";
    :local accountName "jekitik";
    :local groupName "jekitik-read";

    :local apps [/app/find where name=$appName];
    :if ([:len $apps] != 1) do={ :error "Jekitik: instale primeiro a candidata Apps de integracao."; }
    :local appId [:pick $apps 0];
    :if ([/app/get $appId disabled] = true) do={ :error "Jekitik: habilite o App e aguarde a inicializacao."; }
    :local appYaml [/app/get $appId yaml];
    :if (!($appYaml ~ "router_password")) do={ :error "Jekitik: YAML de integracao com secret router_password necessario."; }

    :local rawIP [:tostr [/app/get $appId ip-address]];
    :local slash [:find $rawIP "/"];
    :if ([:typeof $slash] != "nil") do={ :set rawIP [:pick $rawIP 0 $slash]; }
    :local clientIP [:toip $rawIP];
    :if ([:typeof $clientIP] != "ip") do={ :error "Jekitik: endereco IPv4 do App nao disponivel."; }
    :if ($clientIP = 0.0.0.0) do={ :error "Jekitik: aguarde a atribuicao de IP."; }
    :local clientCIDR ($rawIP . "/32");

    :local svcList [/ip/service/find where name="www-ssl" and dynamic=no];
    :if ([:len $svcList] != 1) do={ :error "Jekitik: servico www-ssl nao identificado."; }
    :local svc [:pick $svcList 0];
    :if ([/ip/service/get $svc disabled] = true) do={ :error "Jekitik: habilite www-ssl com certificado e acesso restrito antes de continuar."; }
    :local cert [:tostr [/ip/service/get $svc certificate]];
    :if (($cert = "") || ($cert = "none")) do={ :error "Jekitik: www-ssl exige certificado confiavel."; }
    :if ([/ip/service/webserver/get rest-secure] != true) do={ :error "Jekitik: REST HTTPS desabilitado."; }
    :if ([/ip/service/webserver/get rest-plain] = true) do={ :error "Jekitik: desative REST em HTTP antes de continuar."; }
    :local allowed [/ip/service/get $svc available-from];
    :if ([:len $allowed] = 0) do={ :error "Jekitik: restrinja available-from do www-ssl sem perder o acesso administrativo."; }
    :local sourceAllowed false;
    :foreach prefix in=$allowed do={
        :if ($clientIP in $prefix) do={ :set sourceAllowed true; }
    }
    :if (!$sourceAllowed) do={ :error "Jekitik: IP do App nao autorizado em www-ssl."; }
    :if ($routerHost = "") do={ :set routerHost [:tostr [/app/settings/get router-ip]]; }
    :if (([:len $routerHost] = 0) || !($routerHost ~ "^[A-Za-z0-9.-]+$")) do={ :error "Jekitik: informe o hostname IPv4/DNS presente no SAN do certificado."; }
    :local routerURL ("https://" . $routerHost . ":" . [/ip/service/get $svc port]);

    :local diskName [:tostr [/app/settings/get disk]];
    :if (($diskName = "") || ($diskName = "none")) do={ :error "Jekitik: disco Apps nao configurado."; }
    :local secretPath ($diskName . "/apps/" . $appName . "/secret-router_password");
    :local secretIds [/file/find where name=$secretPath];
    :if ([:len $secretIds] != 1) do={ :error "Jekitik: secret REST nao encontrado. Confira o YAML de bancada."; }
    :local oldEnv [/app/get $appId environment];
    :if ([:len $oldEnv] > 0) do={ :error "Jekitik: existem overrides de ambiente; revise manualmente. Nada foi sobrescrito."; }
    :if (([:len [/user/find where name=$accountName]] > 0) || ([:len [/user/group/find where name=$groupName]] > 0)) do={
        :error "Jekitik: conta ou grupo ja existe. Nenhuma credencial foi alterada; use o procedimento manual.";
    }

    :put ("Jekitik: App=" . $appName . " origem=" . $clientCIDR . " REST=" . $routerURL);
    :put "Jekitik: revise SAN, CA, firewall LAN/WAN e interfaces monitoradas.";
    :if (!$applyChanges) do={
        :put "PREVIA: nenhuma alteracao aplicada. Em bancada, revise e mude applyChanges para true.";
    } else={
        :local secretId [:pick $secretIds 0];
        :local restPassword [/file/get $secretId contents];
        :if (([:len $restPassword] < 24) || !($restPassword ~ "^[A-Za-z0-9]+$")) do={
            :error "Jekitik: formato do secret nao validado; nenhuma alteracao aplicada.";
        }
        :local envs {("portal:JEKITIK_ROUTER_URL=" . $routerURL);("portal:JEKITIK_ROUTER_USER=" . $accountName);"portal:JEKITIK_ROUTER_PASSWORD_FILE=/run/secrets/router_password"};
        :if ([:len $managedInterfaces] > 0) do={
            :set envs ($envs,("portal:JEKITIK_MANAGED_INTERFACES=" . $managedInterfaces));
        }
        :local createdGroup false;
        :local createdUser false;
        :local changedEnv false;
        :onerror failure in={
            /user/group/add name=$groupName policy=read,api,rest-api;
            :set createdGroup true;
            /user/add name=$accountName group=$groupName address=$clientCIDR password=$restPassword comment="Jekitik REST read-only";
            :set createdUser true;
            /app/set $appId environment=$envs;
            :set changedEnv true;
            /app/restart $appId;
        } do={
            :if ($changedEnv) do={
                :onerror restoreFailure in={ /app/set $appId environment=$oldEnv; /app/restart $appId; } do={ :put "Jekitik: rollback do App requer revisao manual."; }
            }
            :if ($createdUser) do={
                :onerror removeFailure in={ /user/remove [/user/find where name=$accountName]; } do={ :put "Jekitik: revise a conta criada."; }
            }
            :if ($createdGroup) do={
                :onerror removeFailure in={ /user/group/remove [/user/group/find where name=$groupName]; } do={ :put "Jekitik: revise o grupo criado."; }
            }
            :error "Jekitik: configuracao interrompida. Confira o App e o rollback; nenhum segredo exibido.";
        }
        :put "Jekitik: parametros aplicados. Valide o diagnostico REST no portal e a selecao de interfaces.";
        :put "Jekitik: ainda nao significa conexao REST homologada. Nao altere TLS para ignorar erros.";
    }
}
