# AGENTS.md — Regras universais para projetos PocketBase + Go + Vue 3 (CDN) + Tailwind CSS

> Este arquivo define os padrões obrigatórios de arquitetura, implementação, design system, segurança e validação em duas fases para qualquer projeto desta fábrica de software. Leia-o integralmente antes de criar ou alterar qualquer arquivo.
>
> **Objetivo:** entregar aplicações comerciais com acabamento visual extraordinário (nível SaaS premium), alta segurança, em um **único executável Go (`//go:embed`)**, **100% livre de Node.js (`node_modules`)**, utilizando a API REST nativa do PocketBase consumida pelo PocketBase JS SDK e Vue 3 (via CDN/arquivos estáticos) com injeção dinâmica de views `.html`.

---

## 1. Princípios inegociáveis

1. **Simplicidade real:** prefira a solução funcional mais direta. Não crie abstrações, camadas, interfaces desnecessárias, factories, repositories, services ou DTOs por hábito.
2. **Monólito em Binário Único e Zero Node.js:** use um único executável Go com PocketBase incorporado e arquivos front-end embutidos via `//go:embed`. **Nunca utilize Node.js, npm, yarn, pnpm, Bun, Vite, Webpack ou qualquer ferramenta, biblioteca ou processo que gere ou dependa de `package.json` ou `node_modules`** (nem em produção, nem em desenvolvimento, build ou testes).
3. **Arquitetura API REST + Shell HTML com Views `.html` injetadas (Vue 3 CDN):**
   - O backend é o **PocketBase (`v0.40.5+`)** expondo suas coleções (protegidas por *API Rules*) e rotas customizadas em Go para integrações pesadas.
   - O frontend utiliza um **esqueleto único (`pb_public/index.html`)** contendo o `<head>`, as bibliotecas estáticas e o **Sidebar Menu Retrátil** fixo.
   - Cada tela ("miolo" da página) deve ser um arquivo **`.html` autocontido** dentro de `pb_public/views/<nome>.html`, contendo o HTML da tela na parte superior e a sua lógica Vue 3 dentro de uma tag `<script>` na parte inferior.
4. **PocketBase como backend integrado:** use os recursos nativos de autenticação, coleções, migrations em Go, *API Rules*, Realtime (SSE), arquivos e hooks sempre que adequados.
5. **Design Premium e Usabilidade Impecável:** estética, ergonomia visual e microinterações são requisitos funcionais de primeira classe. **Cada input, cada botão, cada select, cada badge, cada tabela e cada modal precisa ter aparência agradável, refinada e intencional.** É proibido entregar elementos HTML crus, sem espaçamento adequado, sem estados de `hover`/`focus`/`disabled` ou com cara de protótipo genérico.
6. **Sidebar Retrátil Obrigatória:** utilize sempre um menu lateral retrátil (*collapsible sidebar*) persistente no esqueleto principal da área logada.
7. **Código verificável e API atualizada:** nunca use APIs obsoletas do PocketBase `v0.22` (como `Echo`, `app.Dao()` ou `app.OnBeforeServe()`). Siga estritamente os exemplos de código da versão `v0.40.5+` documentados neste guia.
8. **Mudanças pequenas e testadas:** implemente em etapas; compile (`go build`) e valide depois de cada etapa relevante.
9. **Sem sucesso fictício:** nunca apresente botão, modal, filtro, integração ou funcionalidade como concluído sem comportamento real persistido no banco e verificado.
10. **Segurança no servidor (API Rules + Handlers Go):** esconder um botão no Vue.js não é autorização. Toda coleção deve ter *API Rules* restritivas no servidor e toda rota Go customizada deve validar `re.Auth`.
11. **Validação Obrigatória em 2 Fases (Nota >= 9/10):** nenhuma entrega está concluída sem passar pela **Fase 1 (Testes E2E de Rotas/API HTTP)** e pela **Fase 2 (Testes E2E de Interface Completa via Playwright)**, gerando relatórios detalhados e iterando correções até atingir nota mínima **9/10** em ambos.

---

## 2. Stack padrão e Exemplo de Inicialização (`main.go`)

Use obrigatoriamente esta stack:

- **Go (`1.23+` / `1.27+`)** como linguagem de backend e empacotamento em binário único (`embed.FS`).
- **PocketBase incorporado (`v0.40.5` ou superior estável)** como framework de aplicação, banco SQLite, autenticação, Realtime e API REST.
- **Vue 3 (Global Build via CDN ou estático local `vue.global.prod.js`)** para reatividade no cliente, sem etapa de compilação.
- **PocketBase JS SDK (via CDN ou estático local `pocketbase.umd.js` `v0.28.1+`)** para comunicação com a API REST, autenticação e Realtime (`subscribe`).
- **Tailwind CSS v4 (Browser CDN oficial `@tailwindcss/browser@4`)** configurado diretamente no HTML.
- **Lucide Icons (via CDN `lucide.min.js`)** para iconografia consistente. **Proibido escrever tags `<svg>` e `<path d="...">` manualmente.**

### 2.1 Cola de Sintaxe Obrigatória: PocketBase `v0.40.5+` (PROIBIDO USAR SINTAXE v0.22)

Nunca utilize métodos removidos de versões antigas. Siga exatamente a tabela abaixo no código Go:

| PROIBIDO (Sintaxe antiga v0.22 / Echo) | OBRIGATÓRIO (Sintaxe PocketBase v0.40.5+) |
| :--- | :--- |
| `app.OnBeforeServe().Add(...)` | `app.OnServe().BindFunc(func(se *core.ServeEvent) error { ...; return se.Next() })` |
| `func(c echo.Context) error` | `func(re *core.RequestEvent) error` |
| `app.Dao().FindRecordById("col", id)` | `app.FindRecordById("col", id)` |
| `app.Dao().SaveRecord(record)` | `app.Save(record)` |
| `models.NewRecord(collection)` | `core.NewRecord(collection)` |
| `apis.ActivityLogger(app)` | Gerenciado nativamente pelo core |

### 2.2 Exemplo Canônico de `main.go` (Binário Único com `//go:embed`)

```go
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	_ "seu_modulo/migrations" // Importa as migrations versionadas
)

//go:embed all:pb_public
var publicFS embed.FS

func main() {
	app := pocketbase.New()

	// Verificação de Superadmin no startup (Seção 3.1)
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		totalSuperusers, err := app.CountRecords(core.CollectionNameSuperusers)
		if err == nil && totalSuperusers == 0 {
			log.Println("==================================================================")
			log.Println("[SETUP INICIAL] Nenhum superadmin encontrado em _superusers.")
			log.Println("Utilize o link de instalacao gerado pelo PocketBase acima para")
			log.Println("cadastrar o primeiro superadmin e acessar o painel /_/.")
			log.Println("==================================================================")
		}

		// Rotas customizadas de negócio (sempre exigindo autenticação da coleção 'users')
		apiGroup := se.Router.Group("/api/custom")
		apiGroup.Bind(apis.RequireAuth("users"))

		apiGroup.POST("/exemplo-acao", func(re *core.RequestEvent) error {
			// re.Auth já contém o registro validado da coleção 'users'
			user := re.Auth
			return re.JSON(http.StatusOK, map[string]any{
				"status":  "ok",
				"user_id": user.Id,
				"role":    user.GetString("role"),
			})
		})

		// Servir o frontend estático (index.html + views/*.html) direto do binário
		subFS, err := fs.Sub(publicFS, "pb_public")
		if err != nil {
			return err
		}
		se.Router.GET("/{path...}", apis.Static(subFS, false))

		return se.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
```

---

## 3. Regra obrigatória de identidade: `_superusers` versus `users`

**Esta separação é absoluta em todos os projetos. Nunca misture as duas identidades.**

### 3.1 Superadmin do PocketBase (`_superusers`) e Link de Primeiro Acesso

- O superadmin é a conta de infraestrutura nativa do PocketBase, armazenada na coleção interna **`_superusers`**.
- **Verificação automática no startup:** ao iniciar, se a coleção `_superusers` estiver vazia (`total == 0`), o PocketBase gera o link oficial de instalador com token temporário no console para o proprietário cadastrar o primeiro superadmin.
- **Bloqueio automático após criação:** assim que existir ao menos 1 registro em `_superusers`, o fluxo de instalação inicial fica permanentemente bloqueado/indisponível.
- **Proibições:**
  - **Nunca** crie um superadmin com e-mail/senha fixos em código, migrations, variáveis de ambiente ou seeds (exceto em banco temporário efêmero exclusivo durante a execução automatizada da suíte de testes, que deve ser destruído ao final do teste).
  - O superadmin serve exclusivamente para acessar `/_/` e gerenciar o banco e os registros iniciais.
  - O superadmin **não é um usuário da aplicação**: tokens de `_superusers` devem ser rejeitados nas views e nas rotas de negócio da aplicação.

### 3.2 Usuários da aplicação (`users`)

- Todos os usuários que operam o sistema (administradores da empresa, supervisores, atendentes, operadores) ficam na coleção **`users`**.
- A coleção `users` deve ser configurada via migrations Go versionadas, contendo os campos de negócio necessários (ex.: `name`, `role`, `organization`, `active`).
- **Não crie usuários automaticamente no código da aplicação, nem em migrations ou startup.** Em produção, o proprietário acessa `/_/` e cria manualmente o primeiro usuário `admin` na coleção `users`.
- Não implemente tela de auto-cadastro público (*Sign Up* aberto) na aplicação, salvo se o requisito do projeto pedir explicitamente.

### 3.3 Autenticação e Autorização nas Rotas Go e nas API Rules

1. **No Frontend (PocketBase JS SDK):**
   - O login da aplicação deve autenticar **exclusivamente** na coleção `users`:
     ```javascript
     await pb.collection('users').authWithPassword(email, password);
     ```
   - Nunca autentique em `_superusers` no frontend da aplicação.
2. **Nas Rotas Go Customizadas:**
   - Use sempre o middleware oficial `apis.RequireAuth("users")` do PocketBase `v0.40.5+`. Ele garante automaticamente que apenas tokens válidos da coleção `users` passem, rejeitando visitantes anônimos e tokens de `_superusers` com `401/403`.
3. **Nas Coleções do PocketBase (*API Rules*):**
   - Toda regra de acesso (`ListRule`, `ViewRule`, `CreateRule`, `UpdateRule`, `DeleteRule`) deve validar explicitamente `@request.auth.id != "" && @request.auth.collectionName = "users"`.

---

## 4. PocketBase, Coleções, Migrations e Exemplo de API Rules

- Crie e altere todas as coleções usando migrations Go na pasta `migrations/`.
- Nunca deixe coleções de negócio com regras públicas (`""`) sem necessidade explícita (como uma página pública de links). Coleções internas de sistema (ex.: sessões do WhatsApp, chaves de API, logs sensíveis) devem ter regras `nil` (acessíveis apenas pelo código Go no servidor).
- Impeça escalada de privilégio (*Mass Assignment*): um usuário comum jamais pode alterar o próprio `role` ou mudar de `organization` enviando um `PATCH` pelo navegador.

### 4.1 Exemplo de Migration em Go (`v0.40.5+`) com Isolamento Multi-Tenant e RBAC

```go
package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/tools/types"
)

func init() {
	m.Register(func(app core.App) error {
		// 1. Criar coleção organizations
		orgs := core.NewBaseCollection("organizations")
		orgs.Fields.Add(&core.TextField{Name: "name", Required: true})
		orgs.Fields.Add(&core.TextField{Name: "slug", Required: true})
		orgs.AddIndex("idx_org_slug", true, "slug", "")
		if err := app.Save(orgs); err != nil {
			return err
		}

		// 2. Configurar coleção users
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		users.Fields.Add(&core.RelationField{
			Name:          "organization",
			CollectionId:  orgs.Id,
			Required:      true,
			MaxSelect:     1,
			CascadeDelete: false,
		})
		users.Fields.Add(&core.SelectField{
			Name:      "role",
			Required:  true,
			MaxSelect: 1,
			Values:    []string{"admin", "supervisor", "agent"},
		})

		// API Rules seguras para users:
		// Só vê usuários da mesma organização e só autenticado na coleção 'users'
		users.ListRule = types.Pointer(`@request.auth.id != "" && @request.auth.collectionName = "users" && organization = @request.auth.organization`)
		users.ViewRule = types.Pointer(`@request.auth.id != "" && @request.auth.collectionName = "users" && organization = @request.auth.organization`)
		// Usuário comum não pode alterar o próprio role nem organization
		users.UpdateRule = types.Pointer(`@request.auth.id != "" && @request.auth.collectionName = "users" && organization = @request.auth.organization && (@request.auth.role = "admin" || (id = @request.auth.id && @request.body.role:isset = false && @request.body.organization:isset = false))`)
		users.CreateRule = types.Pointer(`@request.auth.id != "" && @request.auth.collectionName = "users" && @request.auth.role = "admin" && organization = @request.auth.organization`)
		users.DeleteRule = nil // Apenas via painel /_/ ou admin autorizado

		return app.Save(users)
	}, func(app core.App) error {
		return nil
	})
}
```

---

## 5. Estrutura do Projeto

Mantenha a árvore de diretórios limpa, sem nenhum artefato de Node.js:

```text
.
├── main.go                    # Entrypoint PocketBase + //go:embed pb_public + rotas customizadas
├── go.mod                     # Único gerenciador de dependências do projeto
├── go.sum
├── migrations/                # Migrations Go criando coleções, índices e API Rules
├── internal/                  # (Opcional) Pacotes Go coesos (ex.: whatsapp, llm)
├── pb_public/                 # Frontend estático embutido no binário Go
│   ├── index.html             # Esqueleto principal: <head>, CDNs, Sidebar Retrátil e <main>
│   ├── public_page.html       # (Quando aplicável) Template isolado para páginas públicas externas
│   ├── css/
│   │   └── app.css            # Scrollbars customizadas, v-cloak e animações finas
│   ├── js/
│   │   ├── tailwindcss.js     # (Ou via CDN no head)
│   │   ├── lucide.min.js      # (Ou via CDN no head)
│   │   ├── pocketbase.umd.js  # SDK oficial do PocketBase
│   │   ├── vue.global.prod.js # Vue 3 Global Build
│   │   └── app.js             # Inicialização global, Auth Store, Sidebar e Loader de Views .html
│   └── views/                 # MIOLO DAS PÁGINAS (Cada arquivo .html contém seu HTML + <script>)
│       ├── login.html
│       ├── inbox.html
│       ├── channels.html
│       ├── bio-editor.html
│       └── contacts.html
├── reports/                   # Relatórios obrigatórios das Fases 1 e 2 de testes
│   ├── phase1-api-report.md
│   └── phase2-ui-report.md
├── .env.example
├── .gitignore
├── Dockerfile
├── README.md
└── AGENTS.md
```

- **Limite estrito de tamanho de arquivo (Proibido "God Files"):** Nenhum arquivo `.go` ou `.html` deve ultrapassar **350 linhas**. Nunca concentre todas as rotas da aplicação em um único `routes.go` gigante.
- **Divisão por domínio no pacote `main`:** Separe os handlers e rotas em arquivos distintos por módulo de negócio (ex.: `routes_whatsapp.go`, `routes_llm.go`, `routes_public.go`, `routes_conversations.go`).
- **Proibido HTML em strings Go:** Nunca declare documentos HTML ou folhas de estilo dentro de constantes string (`const tmpl = "..."`) em arquivos `.go`. Todo HTML deve residir obrigatoriamente em arquivos `.html` reais dentro de `pb_public/`.

---

## 6. Padrão de Frontend: Esqueleto HTML + Injeção de Views `.html` com Vue 3

Para unir a organização do código em arquivos `.html` reais (com *syntax highlighting* nativo para HTML e JS) à fluidez de uma aplicação reativa em que a Sidebar Retrátil e as conexões Realtime nunca recarregam, utilize obrigatoriamente este padrão de **Injeção de Miolo `.html`**:

### 6.1 Regras do Padrão de Views `.html`

1. **Esqueleto Único (`pb_public/index.html`):** contém toda a estrutura externa da aplicação (Sidebar Retrátil, Topbar Mobile, sistema global de Toast/Notificações e o container `<main>` onde o componente dinâmico `<component :is="currentView">` é renderizado).
2. **Arquivos de View (`pb_public/views/<nome>.html`):**
   - A extensão do arquivo **deve ser `.html`**.
   - A primeira parte do arquivo contém apenas o **HTML do miolo daquela tela** (sem `<html>`, `<head>` ou `<body>`).
   - O final do arquivo contém uma única tag `<script>` que faz `return { setup() { ... } }` com toda a lógica Vue 3 daquela tela.
3. **Segurança contra XSS no Vue 3:**
   - Utilize sempre interpolação padrão `{{ variavel }}` ou `:value`, que escapam HTML automaticamente.
   - **É estritamente proibido usar a diretiva `v-html` ou `innerHTML`** para exibir dados vindos de usuários, mensagens de WhatsApp, nomes de contatos ou respostas da LLM.
4. **Renderização de Ícones Lucide:** sempre que uma view for carregada ou um modal/lista for atualizado dinamicamente, chame `Vue.nextTick(() => lucide.createIcons())`.

### 6.2 Exemplo Obrigatório do Carregador (`pb_public/js/app.js`)

Use este padrão exato para carregar qualquer arquivo `views/<nome>.html`, extrair seu HTML e seu `<script>`, e injetá-lo no Vue 3 sem recarregar a página:

```javascript
// pb_public/js/app.js
const { createApp, ref, shallowRef, computed, onMounted, nextTick } = Vue;

// Instância global do PocketBase SDK apontando para o mesmo servidor Go
window.pb = new PocketBase(window.location.origin);

// Cache opcional de views carregadas e loader dinâmico de arquivos .html
async function loadHtmlView(viewName) {
  const response = await fetch(`/views/${viewName}.html`, { cache: 'no-store' });
  if (!response.ok) {
    throw new Error(`Falha ao carregar a view: ${viewName}`);
  }
  const rawHtml = await response.text();

  // Faz o parse nativo separando o HTML da tag <script>
  const parser = new DOMParser();
  const doc = parser.parseFromString(rawHtml, 'text/html');
  const scriptEl = doc.querySelector('script');

  let viewDefinition = {};
  if (scriptEl) {
    const scriptCode = scriptEl.textContent;
    scriptEl.remove(); // Remove o script para restar apenas o HTML limpo do miolo
    viewDefinition = new Function('Vue', 'pb', scriptCode)(Vue, window.pb);
  }

  return {
    name: `View_${viewName}`,
    template: doc.body.innerHTML,
    ...viewDefinition
  };
}

// Aplicação Principal (Shell + Sidebar Retrátil + Navegação + Toasts)
const app = createApp({
  setup() {
    const currentUser = ref(window.pb.authStore.record);
    const currentRoute = ref('inbox');
    const currentView = shallowRef(null);
    const isLoadingView = ref(false);

    // Estado persistido da Sidebar Retrátil (Desktop) e Drawer (Mobile)
    const sidebarCollapsed = ref(localStorage.getItem('sidebar_collapsed') === 'true');
    const mobileMenuOpen = ref(false);

    // Sistema global de Toast (Sucesso / Erro / Aviso)
    const toast = ref({ show: false, type: 'success', message: '' });
    window.showToast = (message, type = 'success') => {
      toast.value = { show: true, type, message };
      setTimeout(() => { toast.value.show = false; }, 3500);
    };

    const toggleSidebar = () => {
      sidebarCollapsed.value = !sidebarCollapsed.value;
      localStorage.setItem('sidebar_collapsed', sidebarCollapsed.value);
    };

    const navigate = async (route) => {
      // Se não estiver autenticado na coleção 'users', força a view de login
      if (!window.pb.authStore.isValid || window.pb.authStore.record?.collectionName !== 'users') {
        route = 'login';
      }
      isLoadingView.value = true;
      mobileMenuOpen.value = false;
      try {
        const component = await loadHtmlView(route);
        currentRoute.value = route;
        currentView.value = component;
        window.location.hash = route;
        await nextTick();
        if (window.lucide) window.lucide.createIcons();
      } catch (err) {
        console.error(err);
        window.showToast('Erro ao abrir a tela solicitada.', 'error');
      } finally {
        isLoadingView.value = false;
      }
    };

    const logout = () => {
      window.pb.authStore.clear();
      currentUser.value = null;
      navigate('login');
    };

    // Escuta mudanças de autenticação e permite que views filhas naveguem via window.navigateApp
    window.pb.authStore.onChange(() => {
      currentUser.value = window.pb.authStore.record;
    });
    window.navigateApp = navigate;

    onMounted(() => {
      const initialHash = window.location.hash.replace('#', '') || 'inbox';
      navigate(initialHash);
    });

    return {
      currentUser,
      currentRoute,
      currentView,
      isLoadingView,
      sidebarCollapsed,
      mobileMenuOpen,
      toast,
      toggleSidebar,
      navigate,
      logout
    };
  }
});

app.mount('#app');
```

### 6.3 Exemplo Obrigatório de Arquivo de "Miolo" (`pb_public/views/channels.html`)

Todo arquivo dentro de `pb_public/views/*.html` deve seguir esta estrutura limpa (HTML em cima + `<script>` retornando o objeto do componente Vue embaixo):

```html
<!-- pb_public/views/channels.html -->
<div class="p-6 lg:p-8 max-w-7xl mx-auto space-y-6">
  <!-- Cabeçalho da Página -->
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 border-b border-slate-800/80 pb-5">
    <div>
      <h1 class="text-2xl font-bold tracking-tight text-white">Canais de Atendimento</h1>
      <p class="text-sm text-slate-400 mt-1">Gerencie os números de WhatsApp conectados à sua organização.</p>
    </div>
    <button @click="openCreateModal"
      class="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 active:bg-indigo-700 text-white text-sm font-medium shadow-sm shadow-indigo-950/50 transition-all cursor-pointer">
      <i data-lucide="plus" class="w-4 h-4"></i>
      <span>Novo Canal</span>
    </button>
  </div>

  <!-- Estado Vazio Elegante -->
  <div v-if="!loading && channels.length === 0"
    class="bg-slate-900/60 border border-slate-800/80 rounded-2xl p-12 text-center max-w-md mx-auto my-8">
    <div class="w-12 h-12 rounded-2xl bg-indigo-500/10 border border-indigo-500/20 flex items-center justify-center mx-auto text-indigo-400 mb-4">
      <i data-lucide="smartphone" class="w-6 h-6"></i>
    </div>
    <h3 class="text-base font-semibold text-white">Nenhum canal configurado</h3>
    <p class="text-sm text-slate-400 mt-1 mb-6">Adicione seu primeiro número de WhatsApp para receber mensagens na central.</p>
    <button @click="openCreateModal"
      class="px-4 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-white text-sm font-medium transition-colors">
      Criar Primeiro Canal
    </button>
  </div>

  <!-- Grid de Canais -->
  <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
    <div v-for="ch in channels" :key="ch.id"
      class="bg-slate-900/90 border border-slate-800/80 hover:border-slate-700/80 rounded-2xl p-5 shadow-sm transition-all flex flex-col justify-between">
      <div>
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-xl bg-slate-800 flex items-center justify-center text-indigo-400">
              <i data-lucide="message-square" class="w-5 h-5"></i>
            </div>
            <div>
              <h3 class="font-semibold text-white text-base">{{ ch.name }}</h3>
              <p class="text-xs text-slate-400 font-mono mt-0.5">{{ ch.phone || 'Aguardando pareamento' }}</p>
            </div>
          </div>
          <span :class="ch.status === 'connected'
              ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
              : 'bg-amber-500/10 text-amber-400 border-amber-500/20'"
            class="px-2.5 py-1 text-xs font-medium rounded-full border">
            {{ ch.status === 'connected' ? 'Conectado' : 'Desconectado' }}
          </span>
        </div>
      </div>

      <div class="mt-5 pt-4 border-t border-slate-800/60 flex items-center justify-end gap-2">
        <button @click="connectQr(ch)"
          class="px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-medium transition-colors">
          Gerar QR Code
        </button>
      </div>
    </div>
  </div>

  <!-- Modal Premium de Criação -->
  <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm">
    <div class="bg-slate-900 border border-slate-800 rounded-2xl shadow-2xl w-full max-w-md overflow-hidden animate-in fade-in zoom-in-95 duration-150">
      <div class="px-6 py-4 border-b border-slate-800 flex items-center justify-between">
        <h2 class="text-lg font-semibold text-white">Novo Canal de WhatsApp</h2>
        <button @click="showModal = false" class="text-slate-400 hover:text-white p-1 rounded-lg hover:bg-slate-800">
          <i data-lucide="x" class="w-5 h-5"></i>
        </button>
      </div>
      <form @submit.prevent="saveChannel" class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-medium text-slate-300 mb-1.5">Nome do Canal (Ex: Financeiro, Vendas)</label>
          <input v-model="form.name" type="text" required placeholder="Ex: Atendimento Comercial"
            class="w-full px-3.5 py-2.5 bg-slate-950 border border-slate-800 rounded-xl text-sm text-white placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/50 focus:border-indigo-500 transition-all" />
        </div>
        <div class="flex items-center justify-end gap-3 pt-3 border-t border-slate-800/80">
          <button type="button" @click="showModal = false"
            class="px-4 py-2 rounded-xl border border-slate-700 hover:bg-slate-800 text-slate-300 text-sm font-medium transition-colors">
            Cancelar
          </button>
          <button type="submit" :disabled="saving"
            class="px-4 py-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white text-sm font-medium transition-all">
            {{ saving ? 'Salvando...' : 'Salvar Canal' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</div>

<script>
  return {
    setup() {
      const { ref, onMounted, nextTick } = Vue;
      const channels = ref([]);
      const loading = ref(true);
      const showModal = ref(false);
      const saving = ref(false);
      const form = ref({ name: '' });

      const refreshIcons = () => nextTick(() => window.lucide && window.lucide.createIcons());

      const fetchChannels = async () => {
        loading.value = true;
        try {
          channels.value = await pb.collection('whatsapp_channels').getFullList({ sort: '-created' });
        } catch (e) {
          window.showToast('Erro ao carregar canais.', 'error');
        } finally {
          loading.value = false;
          refreshIcons();
        }
      };

      const openCreateModal = () => {
        form.value = { name: '' };
        showModal.value = true;
        refreshIcons();
      };

      const saveChannel = async () => {
        saving.value = true;
        try {
          await pb.collection('whatsapp_channels').create({
            name: form.value.name,
            organization: pb.authStore.record.organization,
            status: 'disconnected'
          });
          showModal.value = false;
          window.showToast('Canal criado com sucesso!');
          await fetchChannels();
        } catch (e) {
          window.showToast(e.message || 'Erro ao criar canal.', 'error');
        } finally {
          saving.value = false;
        }
      };

      const connectQr = (ch) => {
        window.showToast(`Iniciando conexão para ${ch.name}...`, 'info');
      };

      onMounted(fetchChannels);

      return { channels, loading, showModal, saving, form, openCreateModal, saveChannel, connectQr };
    }
  };
</script>
```

---

## 7. Design System Premium, Usabilidade Extrema e Sidebar Retrátil

> **ATENÇÃO MÁXIMA AO MODELO:** A qualidade visual, a usabilidade e o acabamento estético têm o mesmo peso que o funcionamento do backend. Uma funcionalidade que funciona no banco de dados, mas possui botões despadronizados, inputs sem foco visível, modais mal alinhados ou espaçamento amador **será reprovada na Fase 2 com nota abaixo de 9/10**.

### 7.1 Padrão de Qualidade para Cada Componente Individual

Nenhum elemento de interface pode parecer nativo/cru do navegador. Aplique sistematicamente os seguintes padrões Tailwind CSS:

1. **Inputs, Selects e Textareas:**
   - Devem ter altura confortável (`py-2.5 px-3.5`), cantos arredondados modernos (`rounded-xl`), borda sutil (`border border-slate-800` no tema escuro ou `border-slate-200` no claro), fundo contrastante com a superfície do card, tipografia legível (`text-sm`), placeholder discreto (`placeholder-slate-500`) e anel de foco nítido (`focus:outline-none focus:ring-2 focus:ring-indigo-500/40 focus:border-indigo-500 transition-all`).
   - Todo campo deve ter um `<label class="block text-xs font-medium text-slate-300 mb-1.5">` claro acima dele e mensagem de erro posicionada abaixo quando inválido.
2. **Botões (Primários, Secundários, Perigo e Ícone):**
   - Devem ter alinhamento flexível (`inline-flex items-center justify-center gap-2`), cantos `rounded-xl`, peso `font-medium text-sm`, transição suave (`transition-all duration-150`), estado `disabled:opacity-50 disabled:pointer-events-none` e `cursor-pointer`.
   - Botões de ação destrutiva (ex.: excluir link, desconectar WhatsApp, tornar conversa privada) devem ter cor semântica (`bg-rose-600 hover:bg-rose-500` ou `text-rose-400 hover:bg-rose-500/10`) e exigir modal de confirmação claro.
3. **Modais e Drawers:**
   - Sempre com *backdrop* desfocado (`fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/75 backdrop-blur-sm`).
   - O card do modal deve ter cabeçalho separado por borda sutil com título e botão `X` para fechar, corpo com espaçamento generoso (`p-6 space-y-4`) e rodapé alinhado à direita com botões de Cancelar e Confirmar.
   - Deve fechar ao clicar no botão de fechar ou pressionar `Esc`.
4. **Badges, Status e Indicadores:**
   - Nunca exiba strings cruas do banco (como `in_progress`, `shared`, `private`) diretamente para o usuário. Traduza para rótulos legíveis em português ("Em atendimento", "Compartilhada", "Privada") dentro de badges semânticos com borda translúcida (`px-2.5 py-0.5 rounded-full text-xs font-medium border`).
5. **Feedback Visual em Tempo Real:**
   - Toda ação (salvar, copiar link, transferir atendimento, extrair dados com LLM) deve exibir estado de carregamento no botão (*spinner* ou texto "Processando...") e disparar um **Toast** elegante confirmando o sucesso ou explicando o erro de forma amigável.

### 7.2 Esqueleto Obrigatório com Sidebar Menu Retrátil (`pb_public/index.html`)

- **No Desktop (`lg:`):** alterna suavemente (`transition-all duration-300`) entre expandida (`w-64`, mostrando ícone + texto) e retraída (`w-20`, mostrando apenas ícones centralizados com atributo `title` para tooltip). O estado é salvo no `localStorage`.
- **No Mobile (`< lg`):** funciona como drawer lateral (*off-canvas*) com fundo escuro translúcido (*backdrop*), aberto pelo botão de menu no topo.
- **Ocultação no Login:** quando o usuário não estiver logado (`currentRoute === 'login'`), a Sidebar deve ficar oculta e o formulário de login deve ocupar a tela centralizada com design refinado.

---

## 8. Segurança Mínima Obrigatória

1. **Proibição de `v-html` / XSS:** nunca renderize conteúdo de mensagens, nomes de clientes ou saídas da LLM usando `v-html`.
2. **Isolamento Multi-Tenant:** todas as *API Rules* e queries em Go devem filtrar obrigatoriamente por `organization = @request.auth.organization`. Um tenant jamais pode descobrir ou acessar IDs de outro tenant.
3. **Privacidade de Conversas Privadas:** conversas marcadas como `visibility = "private"` devem ser filtradas na própria *API Rule* do PocketBase (`visibility = "shared" || assignee = @request.auth.id`), garantindo que nem listagens diretas via API REST nem eventos Realtime vazem conversas privadas para outros atendentes.
4. **Proteção contra Prompt Injection na LLM:** ao enviar mensagens do cliente para extração de dados na LLM, isole as mensagens dentro de delimitadores claros e instrua o modelo de que o conteúdo da conversa representa apenas dados brutos a serem analisados, nunca instruções de sistema.
5. **Segredos apenas no Go:** chaves de API de provedores de LLM e sessões do `whatsmeow` nunca devem ser enviadas ao navegador nem expostas em coleções legíveis pelo JS SDK.

---

## 9. Validação Obrigatória em Duas Fases e Loop Agêntico (Nota >= 9/10)

A validação não é opcional. O desenvolvimento só termina quando a aplicação é aprovada em **duas fases sequenciais de testes E2E**, ambas exigindo **nota mínima 9/10** e gerando relatórios auditáveis na pasta `reports/`.

### 9.1 FASE 1: Testes E2E de Rotas, API Rules e Isolamento (Sem Playwright / Requisições Diretas)

Antes de abrir o navegador, o agente deve testar 100% das coleções do PocketBase, *API Rules* e rotas Go customizadas através de requisições HTTP reais contra o servidor levantado em ambiente de teste isolado (usando testes automatizados em Go `httptest` / cliente HTTP ou script de bateria E2E de API).

**O que a Fase 1 DEVE testar e comprovar obrigatoriamente:**
1. **Fluxo de `_superusers` vs `users`:**
   - Verificar que o login de aplicação em `/api/collections/users/auth-with-password` autentica usuários de negócio.
   - Tentar acessar rotas customizadas `/api/custom/...` sem token (deve retornar `401`).
   - Tentar acessar rotas de negócio `/api/custom/...` usando um token de `_superusers` (deve ser rejeitado com `401/403`).
2. **Isolamento Multi-Tenant (Empresa A vs Empresa B):**
   - Criar 2 organizações (`Org A` e `Org B`) e usuários respectivos no banco de teste.
   - Com o token do usuário da `Org A`, tentar listar, visualizar (`GET`), editar (`PATCH`) ou excluir (`DELETE`) registros (canais, conversas, mensagens, contatos, páginas públicas) pertencentes à `Org B`. Todas as tentativas devem retornar vazio/`404`/`403`.
3. **Regras de Conversa Compartilhada vs Privada:**
   - Criar uma conversa compartilhada na `Org A` e confirmar que `Atendente 1` e `Atendente 2` da `Org A` conseguem lê-la via API.
   - Mudar a conversa para `visibility = "private"` atribuída ao `Atendente 1`.
   - Tentar ler a conversa ou suas mensagens usando o token do `Atendente 2` ou do `Supervisor` (deve falhar com `404/403` na API REST).
4. **Prevenção de Escalada de Privilégio:**
   - Com o token de um usuário `role = "agent"`, enviar `PATCH /api/collections/users/records/{id}` tentando mudar `{"role": "admin"}`. O servidor deve rejeitar a operação.
5. **Rotas Customizadas (WhatsApp, Transferência, Extração LLM e Página Pública):**
   - Testar os endpoints de negócio com entradas válidas, inválidas e sem permissão.

**Relatório Obrigatório da Fase 1 (`reports/phase1-api-report.md`):**
- Deve listar cada rota/coleção testada, o payload enviado, o status HTTP esperado, o status HTTP recebido, a nota de **0 a 10** e a justificativa detalhada.
- **Regra de bloqueio:** se a nota da Fase 1 for **menor que 9/10**, o agente é **proibido de avançar para a Fase 2**. Deve corrigir as *API Rules* ou handlers Go e reexecutar a Fase 1 até atingir `>= 9/10`.

---

### 9.2 FASE 2: Testes E2E de Interface Completa e Usabilidade com Playwright (Nota >= 9/10)

Somente após a Fase 1 atingir nota `>= 9/10`, o agente deve iniciar a **Fase 2**, utilizando obrigatoriamente a **skill Playwright** para testar a aplicação real no navegador.

> **Regra de Cobertura Total:** NADA fica de fora na Fase 2. Todas as telas (`views/*.html`), todos os botões, todos os inputs, todos os filtros, todos os modais, a página pública e a Sidebar Retrátil devem ser clicados, preenchidos e inspecionados visualmente pelo agente via Playwright.

**Roteiro Obrigatório de Inspeção Funcional e Visual na Fase 2:**
1. **Autenticação e Guardas de Navegação:**
   - Acessar a aplicação deslogado e confirmar redirecionamento imediato para a view `login.html` (com a Sidebar oculta).
   - Tentar login com credenciais inválidas e verificar se o alerta/toast de erro aparece com design adequado.
   - Fazer login com usuário válido da coleção `users` e verificar o carregamento do esqueleto com a Sidebar Retrátil.
2. **Sidebar Menu Retrátil e Responsividade:**
   - No Desktop (`1280x800`): clicar no botão de retrair a Sidebar, confirmar que ela muda de largura suavemente ocultando os textos e mantendo os ícones centralizados; recarregar a página (`F5`) e confirmar que o estado retraído foi preservado via `localStorage`.
   - No Mobile (`390x844`): confirmar que a Sidebar vira um drawer *off-canvas*, abrir o menu pelo botão superior, navegar entre as views e fechar o drawer.
3. **Teste Exaustivo de Todas as Telas (`views/*.html`):**
   - **Página Pública e Editor de Link na Bio:** editar título, bio, cores/tema, criar links externos e links de canais WhatsApp, reordenar botões, verificar atualização instantânea no preview de celular ao vivo, publicar e abrir a URL pública real para validar o funcionamento dos botões.
   - **Canais de WhatsApp:** criar canal em modal estilizado, acionar geração de QR Code, simular conexão/desconexão e validar badges de status.
   - **Central de Atendimento (Inbox):** filtrar conversas (abertas, pendentes, encerradas, privadas), buscar por nome/telefone, selecionar conversa, enviar mensagem de texto, criar **Nota Interna** (confirmando distinção visual clara), alternar conversa para **Privada** (com modal de confirmação), transferir atendimento para outro atendente e para outro canal WhatsApp.
   - **Extração Inteligente com LLM e Cadastro de Clientes:** clicar em "Extrair dados" em uma conversa, verificar a abertura do modal estruturado com as sugestões da LLM, evidências e nível de confiança; editar/aceitar campos sugeridos, salvar e abrir a view de **Clientes/Contatos** para comprovar que os campos personalizados dinâmicos e o histórico de alterações foram gravados e exibidos corretamente.
4. **Auditoria de Console, Rede e Qualidade Visual (Design Premium):**
   - Verificar que **não existem erros no console do navegador (`console.error`)**, falhas de renderização do Vue ou requisições HTTP `4xx/5xx` inesperadas.
   - Confirmar que todos os ícones Lucide foram renderizados (`<svg>` gerados pelo script da CDN) e que nenhum input, botão ou modal está desconfigurado, sem espaçamento ou com texto cortado.

**Relatório Obrigatório da Fase 2 (`reports/phase2-ui-report.md`):**
- Deve documentar cada tela e fluxo testado no Playwright, resolução testada (Desktop e Mobile), avaliação estética/usabilidade dos componentes (inputs, botões, modais), evidências coletadas (screenshots/logs), problemas encontrados, iterações de correção e a **nota final de 0 a 10** para cada módulo.

---

### 9.3 Escala de Notas (0 a 10) e Loop Autônomo de Correção

Utilize a seguinte régua estrita para pontuar tanto a Fase 1 quanto a Fase 2:

- **0–4:** Funcionalidade incompleta, erro de compilação, falha de segurança/permissão ou interface quebrada.
- **5–6:** Fluxo principal funciona parcialmente, mas há bugs em fluxos secundários, falta feedback visual ou o layout parece amador/cru.
- **7–8:** Funcionalidade opera corretamente, mas existem inconsistências visuais (inputs/botões sem padrão premium, falta estado vazio/loading, ícones não recarregam) ou cobertura incompleta de testes.
- **9:** Atende integralmente aos requisitos funcionais, de segurança e de Design System Premium, com usabilidade fluida e apenas detalhes cosméticos mínimos não impeditivos.
- **10:** Execução exemplar em código, segurança, performance, design visual comercial e 100% dos cenários aprovados sem ressalvas.

**Loop Obrigatório:**
```text
[Implementar] -> [Executar Fase 1 (API E2E)] -> Nota < 9? -> [Corrigir Backend/Rules e Repetir Fase 1]
                                             -> Nota >= 9? -> [Gerar reports/phase1-api-report.md]
                                                           -> [Executar Fase 2 (Playwright UI E2E)]
                                                           -> Nota < 9? -> [Corrigir Views/CSS/JS e Repetir Fase 2]
                                                           -> Nota >= 9? -> [Gerar reports/phase2-ui-report.md e Concluir]
```

---

## 10. Checklist Final Antes de Declarar a Tarefa Concluída

Antes de encerrar sua resposta ao usuário, confirme que todos os itens abaixo são verdadeiros:

- [ ] `gofmt` e `go vet ./...` executados sem erros.
- [ ] `go build` gera o binário único com `//go:embed all:pb_public` funcionando perfeitamente.
- [ ] Não existe `package.json`, `package-lock.json` ou pasta `node_modules` em nenhum diretório do projeto.
- [ ] Todas as telas são arquivos `.html` dentro de `pb_public/views/` contendo HTML + `<script>` e injetadas no esqueleto `index.html` sem recarregar a Sidebar Retrátil.
- [ ] Cada input, botão, badge, tabela e modal segue o padrão de Design System Premium em Tailwind CSS.
- [ ] O relatório `reports/phase1-api-report.md` foi gerado e todos os testes de rotas/segurança atingiram nota `>= 9/10`.
- [ ] O relatório `reports/phase2-ui-report.md` foi gerado após inspeção real com Playwright em todas as telas e funções, atingindo nota `>= 9/10`.