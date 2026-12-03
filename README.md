# Gestão Escolar

Sistema de gestão escolar (alunos, professores, turmas, notas) em Go + PocketBase + Vue 3 + Tailwind.

## Como rodar

```bash
go build -o escolar .
./escolar serve
```

Acesse `http://localhost:8090/` — no primeiro acesso, crie o superadmin em `/_/` (link impresso no console), depois crie o usuário da aplicação via `/_/` (coleção `users`).

## Stack
- Go + PocketBase v0.40.5 (binário único, `//go:embed`)
- Vue 3 (CDN) + Tailwind CSS (CDN) + Lucide icons
- Views `.html` injetadas dinamicamente
