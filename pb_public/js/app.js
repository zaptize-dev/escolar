const { createApp, ref, shallowRef, computed, onMounted, nextTick } = Vue;
window.pb = new PocketBase(window.location.origin);

async function loadHtmlView(viewName) {
  const response = await fetch(`/views/${viewName}.html`, { cache: 'no-store' });
  if (!response.ok) throw new Error(`Falha ao carregar a view: ${viewName}`);
  const rawHtml = await response.text();
  const parser = new DOMParser();
  const doc = parser.parseFromString(rawHtml, 'text/html');
  const scriptEl = doc.querySelector('script');
  let viewDefinition = {};
  if (scriptEl) {
    const scriptCode = scriptEl.textContent;
    scriptEl.remove();
    viewDefinition = new Function('Vue', 'pb', scriptCode)(Vue, window.pb);
  }
  return { name: `View_${viewName}`, template: doc.body.innerHTML, ...viewDefinition };
}

const app = createApp({
  setup() {
    const currentUser = ref(window.pb.authStore.record);
    const currentRoute = ref('dashboard');
    const isLoginRoute = computed(() => currentRoute.value === 'login');
    const currentView = shallowRef(null);
    const isLoadingView = ref(false);
    const sidebarCollapsed = ref(localStorage.getItem('sidebar_collapsed') === 'true');
    const toast = ref({ show: false, type: 'success', message: '' });

    const navItems = [
      { route: 'dashboard', label: 'Dashboard', icon: 'layout-dashboard' },
      { route: 'students', label: 'Alunos', icon: 'users' },
      { route: 'teachers', label: 'Professores', icon: 'graduation-cap' },
      { route: 'classes', label: 'Turmas', icon: 'book-open' },
      { route: 'grades', label: 'Notas', icon: 'clipboard-check' },
    ];

    const initials = computed(() => {
      const email = currentUser.value?.email || '?';
      return email.slice(0, 2).toUpperCase();
    });

    window.showToast = (message, type = 'success') => {
      toast.value = { show: true, type, message };
      setTimeout(() => { toast.value.show = false; }, 3500);
    };

    const toggleSidebar = () => {
      sidebarCollapsed.value = !sidebarCollapsed.value;
      localStorage.setItem('sidebar_collapsed', sidebarCollapsed.value);
    };

    const navigate = async (route) => {
      if (!window.pb.authStore.isValid) { route = 'login'; }
      isLoadingView.value = true;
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

    window.navigateApp = navigate;
    window.pb.authStore.onChange(() => { currentUser.value = window.pb.authStore.record; });

    onMounted(() => {
      const initialHash = window.location.hash.replace('#', '') || 'dashboard';
      navigate(initialHash);
    });

    return { currentUser, currentRoute, currentView, isLoadingView, sidebarCollapsed, navItems, toast, initials, toggleSidebar, navigate, logout, isLoginRoute };
  }
});

app.mount('#app');
