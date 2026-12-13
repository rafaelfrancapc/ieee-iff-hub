# HUB IEEE IFF Campos Centro

Área de Membros e central operacional dos serviços do Ramo Estudantil IEEE IFF Campos Centro, implementada com **Go (Gin)** no backend e **Vue 3 + TypeScript + Tailwind CSS v4** no frontend.

## Serviços integrados

| Serviço | Software | Endereço |
| --- | --- | --- |
| Nuvem e arquivos | Nextcloud | `https://nuvem.ieeeiffcampos.com.br` |
| Minha conta | LLDAP | `https://sso.ieeeiffcampos.com.br` |
| Webmail | Roundcube | `https://mail.ieeeiffcampos.com.br` |
| Administração | Proxmox VE | `https://admin.ieeeiffcampos.com.br` |
| Monitoramento | Grafana | `https://monitoramento.ieeeiffcampos.com.br` |

O HUB direciona para os serviços hospedados na infraestrutura do Ramo e inclui menu **Minha conta** apontando para o portal LLDAP (`sso.ieeeiffcampos.com.br`). O HUB não solicita nem armazena senhas.

## Executar com Docker / Podman

    docker compose up --build -d

Abra `http://127.0.0.1:8080`. O Compose publica somente em `127.0.0.1`, com usuário sem privilégios (`10001:10001`), sistema de arquivos em leitura e limite de `128m` de RAM.

## Desenvolvimento local

Backend Go Gin:

    cd backend
    go test ./...
    PORT=8080 STATIC_DIR=../frontend/dist go run ./cmd/hub

Frontend Vue 3 + Tailwind CSS:

    cd frontend
    npm install
    npm run dev

## Variáveis de ambiente

Consulte `.env.example` para sobrescrever os endereços dos serviços principais ou habilitar módulos opcionais (`HUB_REPOSITORIES_URL`, `HUB_INVENTORY_URL`, `HUB_INTERNAL_DOCS_URL`, `HUB_WEBSITE_URL`, `HUB_SUPPORT_EMAIL`).

## Implantação e proxy reverso

Para substituir a versão anterior com Docker ou Podman e expor o serviço em proxy reverso (Cloudflare Tunnel, Nginx, Caddy ou Traefik), consulte o guia completo em [docs/IMPLANTACAO.md](docs/IMPLANTACAO.md).
