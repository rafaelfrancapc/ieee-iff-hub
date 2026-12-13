import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '@/views/HomeView.vue'
import ServicesView from '@/views/ServicesView.vue'
import DocumentsView from '@/views/DocumentsView.vue'
import EntryDetailView from '@/views/EntryDetailView.vue'
import ChaptersView from '@/views/ChaptersView.vue'
import ChapterDetailView from '@/views/ChapterDetailView.vue'
import SearchView from '@/views/SearchView.vue'
import HelpView from '@/views/HelpView.vue'
import NotFoundView from '@/views/NotFoundView.vue'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior() {
    return { top: 0 }
  },
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
      meta: { title: 'Área de Membros' },
    },
    {
      path: '/servicos',
      name: 'services',
      component: ServicesView,
      meta: { title: 'Serviços' },
    },
    {
      path: '/servicos/:slug',
      name: 'service-detail',
      component: EntryDetailView,
      props: { collection: 'servicos' },
      meta: { title: 'Serviço' },
    },
    {
      path: '/documentos',
      name: 'documents',
      component: DocumentsView,
      meta: { title: 'Documentação' },
    },
    {
      path: '/documentos/:slug',
      name: 'document-detail',
      component: EntryDetailView,
      props: { collection: 'documentos' },
      meta: { title: 'Documento' },
    },
    {
      path: '/capitulos',
      name: 'chapters',
      component: ChaptersView,
      meta: { title: 'Capítulos' },
    },
    {
      path: '/capitulos/:slug',
      name: 'chapter-detail',
      component: ChapterDetailView,
      meta: { title: 'Capítulo' },
    },
    {
      path: '/busca',
      name: 'search',
      component: SearchView,
      meta: { title: 'Busca' },
    },
    {
      path: '/ajuda',
      name: 'help',
      component: HelpView,
      meta: { title: 'Ajuda' },
    },
    {
      path: '/admin/entrar',
      name: 'admin-login',
      component: () => import('@/views/admin/AdminLoginView.vue'),
      meta: { title: 'Administração · Entrar' },
    },
    {
      path: '/admin',
      component: () => import('@/views/admin/AdminLayout.vue'),
      children: [
        {
          path: '',
          redirect: '/admin/servicos',
        },
        {
          path: 'servicos',
          name: 'admin-services',
          component: () => import('@/views/admin/AdminServicesView.vue'),
          meta: { title: 'Administração · Serviços' },
        },
        {
          path: 'documentos',
          name: 'admin-documents',
          component: () => import('@/views/admin/AdminDocumentsView.vue'),
          meta: { title: 'Administração · Documentação' },
        },
        {
          path: 'capitulos',
          name: 'admin-chapters',
          component: () => import('@/views/admin/AdminChaptersView.vue'),
          meta: { title: 'Administração · Capítulos' },
        },
        {
          path: 'configuracoes',
          name: 'admin-settings',
          component: () => import('@/views/admin/AdminSettingsView.vue'),
          meta: { title: 'Administração · Configurações' },
        },
        {
          path: 'historico',
          name: 'admin-audit',
          component: () => import('@/views/admin/AdminAuditView.vue'),
          meta: { title: 'Administração · Histórico' },
        },
      ],
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: NotFoundView,
      meta: { title: 'Página não encontrada' },
    },
  ],
})

router.afterEach((to) => {
  const section = typeof to.meta.title === 'string' ? to.meta.title : 'Área de Membros'
  document.title = `${section} | HUB IEEE IFF Campos Centro`
})

export default router
