# Guia de Implantação e Substituição do HUB

Este documento detalha como substituir o serviço anterior (Java / Spring Boot) pela nova versão em **Go (Gin) + Vue 3**, subindo o contêiner com **Docker** ou **Podman** e expondo `hub.ieeeiffcampos.com.br` corretamente atrás de um proxy reverso.

---

## 1. Preparação e remoção do serviço anterior

Como tanto a versão anterior quanto a nova escutam na porta `8080` em `127.0.0.1`, é necessário parar o serviço antigo antes de subir o novo.

### 1.1. Se o serviço anterior rodava via Docker Compose

No diretório da instalação anterior:

```bash
docker compose down
```

Se houver imagem antiga que não será mais utilizada:

```bash
docker image rm ieee-iff-hub:local 2>/dev/null || true
```

### 1.2. Se o serviço anterior rodava via Podman

```bash
podman compose down 2>/dev/null || true
podman stop ieee-iff-hub 2>/dev/null || true
podman rm ieee-iff-hub 2>/dev/null || true
```

### 1.3. Se rodava diretamente no host (JAR / systemd)

```bash
sudo systemctl stop ieee-hub 2>/dev/null || true
sudo systemctl disable ieee-hub 2>/dev/null || true
```

Confirme que a porta `8080` está livre:

```bash
ss -tulpn | grep :8080 || echo "Porta 8080 livre"
```

---

## 2. Configuração do ambiente (`.env`)

No diretório raiz do novo repositório, crie o arquivo `.env` a partir do modelo:

```bash
cp .env.example .env
```

Edite `.env` caso queira ajustar os endereços dos serviços ou habilitar módulos adicionais:

```dotenv
# Serviços principais hospedados no Proxmox
HUB_NEXTCLOUD_URL=https://nuvem.ieeeiffcampos.com.br
HUB_ACCOUNT_URL=https://sso.ieeeiffcampos.com.br
HUB_MAIL_URL=https://mail.ieeeiffcampos.com.br
HUB_ADMIN_URL=https://admin.ieeeiffcampos.com.br
HUB_MONITORING_URL=https://monitoramento.ieeeiffcampos.com.br

# Módulos adicionais e contatos opcionais
HUB_REPOSITORIES_URL=
HUB_INVENTORY_URL=
HUB_INTERNAL_DOCS_URL=
HUB_WEBSITE_URL=
HUB_SUPPORT_EMAIL=suporte@ieeeiffcampos.com.br

# Persistência SQLite e autenticação administrativa via LLDAP (/admin)
HUB_DB_PATH=/data/hub.db
HUB_COOKIE_SECURE=true
HUB_LDAP_URL=ldap://IP_DO_LLDAP:3890
HUB_LDAP_BASE_DN=dc=ieeeiffcampos,dc=com,dc=br
HUB_LDAP_BIND_DN=
HUB_LDAP_BIND_PASSWORD=
HUB_LDAP_ADMIN_GROUPS=hub_admins,lldap_admin
```

### 2.1. Integração com o LLDAP no mesmo node Proxmox

O painel administrativo (`/admin`) autentica diretamente na porta LDAP do seu container LLDAP (`3890` por padrão):

1. No portal LLDAP (`sso.ieeeiffcampos.com.br`), crie um grupo chamado `hub_admins` e adicione os membros da diretoria autorizados a editar o HUB.
2. Em `HUB_LDAP_URL`, informe o IP interno da VM/container LLDAP na rede do Proxmox (ex.: `ldap://10.10.10.20:3890` ou `ldaps://...`).
3. Opcionalmente, crie uma conta de leitura (`hub_reader`) no grupo `lldap_strict_readonly` e preencha `HUB_LDAP_BIND_DN=uid=hub_reader,ou=people,dc=ieeeiffcampos,dc=com,dc=br` e `HUB_LDAP_BIND_PASSWORD=...` para permitir login tanto por usuário (`uid`) quanto por e-mail (`mail`). Sem `HUB_LDAP_BIND_DN`, o HUB realiza *bind* direto por `uid=<usuario>,ou=people,<BASE_DN>`.
4. Mantenha `HUB_COOKIE_SECURE=true` em produção (HTTPS atrás do proxy reverso). Para testes locais em `http://127.0.0.1:8080`, use `HUB_COOKIE_SECURE=false`.

> **Observação:** os dados editados no `/admin` (serviços, documentação, diretorias e histórico) ficam salvos em `/data/hub.db` (volume persistente `hub_data`). Para fazer backup, basta copiar o arquivo `/data/hub.db` do volume.

> **Observação:** o novo HUB consome apenas ~15–30 MB de RAM em execução (limite configurado em `128m` no `compose.yml`), roda como usuário sem privilégios (`10001:10001`), com sistema de arquivos em modo somente leitura (`read_only: true`) e todas as *capabilities* removidas (`cap_drop: [ALL]`).

---

## 3. Subindo com Docker

### 3.1. Build e inicialização

```bash
docker compose up --build -d
```

### 3.2. Verificação de status e logs

```bash
docker compose ps
docker compose logs -f --tail=50
```

Para atualizar após novas alterações no código:

```bash
git pull
docker compose up --build -d
```

---

## 4. Subindo com Podman

### 4.1. Opção A — Usando `podman compose`

Se `podman-compose` ou o plugin `docker-compose` estiver instalado:

```bash
podman compose up --build -d
podman compose ps
podman compose logs -f
```

### 4.2. Opção B — Usando `podman build` e `podman run` diretamente

```bash
podman build -t ieee-iff-hub:local .

podman run -d \
  --name ieee-iff-hub \
  --restart unless-stopped \
  --env-file .env \
  --read-only \
  --tmpfs /tmp:size=16m,mode=1777 \
  --cap-drop=ALL \
  --security-opt=no-new-privileges:true \
  --memory=128m \
  --cpus=0.5 \
  -v hub_data:/data \
  -p 127.0.0.1:8080:8080 \
  localhost/ieee-iff-hub:local
```

### 4.3. Persistência no boot com `systemd` (Podman rootless)

Para garantir que o contêiner inicie automaticamente após reinicializações da VM/servidor sem depender de login interativo:

1. Habilite *linger* para o usuário que executa o Podman:

```bash
sudo loginctl enable-linger "$USER"
```

2. Crie o arquivo Quadlet em `~/.config/containers/systemd/ieee-iff-hub.container`:

```ini
[Unit]
Description=HUB IEEE IFF Campos Centro
After=network-online.target

[Container]
Image=localhost/ieee-iff-hub:local
ContainerName=ieee-iff-hub
EnvironmentFile=%h/ieee-iff-hub/.env
Volume=hub_data.volume:/data
PublishPort=127.0.0.1:8080:8080
ReadOnly=true
Tmpfs=/tmp:size=16m,mode=1777
DropCapability=ALL
SecurityLabelDisable=false
NoNewPrivileges=true
Memory=128m

[Service]
Restart=always
TimeoutStartSec=30

[Install]
WantedBy=default.target
```

3. Recarregue o systemd do usuário e inicie o serviço:

```bash
systemctl --user daemon-reload
systemctl --user start ieee-iff-hub
systemctl --user status ieee-iff-hub
```

*(Ajuste `EnvironmentFile=%h/ieee-iff-hub/.env` para o caminho real do seu `.env`.)*

---

## 5. Exposição correta no Proxy Reverso

O contêiner publica **apenas** em `127.0.0.1:8080` por segurança. Escolha abaixo o proxy utilizado na sua infraestrutura.

### 5.1. Cloudflare Tunnel (`cloudflared`)

Veja o exemplo base em `deploy/cloudflared.yml.example`.

- **Se o `cloudflared` roda diretamente no mesmo host/VM:**

```yaml
tunnel: SEU_UUID_DO_TUNEL
credentials-file: /etc/cloudflared/SEU_UUID_DO_TUNEL.json

ingress:
  - hostname: hub.ieeeiffcampos.com.br
    service: http://127.0.0.1:8080
  - service: http_status:404
```

- **Se o `cloudflared` roda em outro contêiner Docker/Podman na mesma rede:**
  Conecte os dois contêineres na mesma rede interna (por exemplo `proxy_net`) e aponte para o nome do serviço:

```yaml
ingress:
  - hostname: hub.ieeeiffcampos.com.br
    service: http://hub:8080
  - service: http_status:404
```

### 5.2. Nginx

Exemplo de *server block* com terminação TLS (Let's Encrypt / Certbot) e cabeçalhos corretos:

```nginx
server {
    listen 80;
    listen [::]:80;
    server_name hub.ieeeiffcampos.com.br;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name hub.ieeeiffcampos.com.br;

    ssl_certificate     /etc/letsencrypt/live/hub.ieeeiffcampos.com.br/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/hub.ieeeiffcampos.com.br/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;

        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        proxy_connect_timeout 10s;
        proxy_read_timeout    30s;
    }
}
```

> **Importante:** não sobrescreva o cabeçalho `Content-Security-Policy` no Nginx caso já exista uma política global conflitando; o próprio backend Go já envia `Content-Security-Policy`, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff` e `Referrer-Policy`.

### 5.3. Caddy

No `Caddyfile`:

```caddyfile
hub.ieeeiffcampos.com.br {
    encode zstd gzip
    reverse_proxy 127.0.0.1:8080
}
```

### 5.4. Traefik (via labels no `compose.yml`)

Se o Traefik estiver em uma rede externa (ex.: `proxy`), adicione a rede ao serviço `hub` e configure os rótulos:

```yaml
services:
  hub:
    # ... configurações existentes ...
    networks:
      - proxy
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.ieee-hub.rule=Host(`hub.ieeeiffcampos.com.br`)"
      - "traefik.http.routers.ieee-hub.entrypoints=websecure"
      - "traefik.http.routers.ieee-hub.tls.certresolver=letsencrypt"
      - "traefik.http.services.ieee-hub.loadbalancer.server.port=8080"

networks:
  proxy:
    external: true
```

---

## 6. Checklist de verificação pós-implantação

Execute no servidor após subir o contêiner e configurar o proxy:

```bash
# 1. Saúde local do contêiner
curl -s http://127.0.0.1:8080/healthz
# Esperado: {"status":"UP"}

# 2. Catálogo e configurações carregadas
curl -s http://127.0.0.1:8080/api/v1/bootstrap | head -c 300

# 3. Redirecionamentos de serviços
for r in nuvem webmail conta proxmox monitoramento; do
  curl -s -o /dev/null -D - "http://127.0.0.1:8080/acessar/$r" | grep -i '^location:'
done

# 4. Teste externo via HTTPS após configurar o proxy
curl -sI https://hub.ieeeiffcampos.com.br/healthz
```

Se todos os testes retornarem `HTTP 200` no `/healthz` e `HTTP 302` com os respectivos subdomínios em `/acessar/*`, a migração foi concluída com sucesso.
