import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AppLayout from '@/layouts/AppLayout.vue'
import StudioLayout from '@/layouts/StudioLayout.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: AppLayout,
      children: [
        { path: '', name: 'feed', component: () => import('@/pages/FeedPage.vue') },
        { path: 'articles', name: 'articles', component: () => import('@/pages/FeedPage.vue') },
        { path: 'memes', name: 'memes', component: () => import('@/pages/FeedPage.vue') },
        { path: 'p/:slug', name: 'post', component: () => import('@/pages/PostDetailPage.vue') },
        {
          path: 'authors/:username',
          name: 'author-profile',
          component: () => import('@/pages/AuthorProfilePage.vue'),
        },
        { path: 'login', name: 'login', component: () => import('@/pages/LoginPage.vue') },
        { path: 'register', name: 'register', component: () => import('@/pages/RegisterPage.vue') },
        {
          path: 'account',
          name: 'account',
          component: () => import('@/pages/AccountPage.vue'),
          meta: { requiresAuth: true },
        },
      ],
    },
    {
      path: '/studio',
      component: StudioLayout,
      meta: { requiresAuthor: true },
      children: [
        { path: '', name: 'studio', component: () => import('@/pages/studio/DashboardPage.vue') },
        { path: 'posts', name: 'studio-posts', component: () => import('@/pages/studio/PostListPage.vue') },
        {
          path: 'posts/new',
          name: 'studio-post-new',
          component: () => import('@/pages/studio/PostEditorPage.vue'),
        },
        {
          path: 'posts/:id/edit',
          name: 'studio-post-edit',
          component: () => import('@/pages/studio/PostEditorPage.vue'),
        },
        { path: 'tasks', name: 'studio-tasks', component: () => import('@/pages/studio/TaskBoardPage.vue') },
        { path: 'media', name: 'studio-media', component: () => import('@/pages/studio/MediaLibraryPage.vue') },
      ],
    },
    {
      path: '/admin',
      component: AdminLayout,
      meta: { requiresAdmin: true },
      children: [
        { path: '', name: 'admin', component: () => import('@/pages/admin/DashboardPage.vue') },
        { path: 'invites', name: 'admin-invites', component: () => import('@/pages/admin/InvitesPage.vue') },
        {
          path: 'comments',
          name: 'admin-comments',
          component: () => import('@/pages/admin/CommentModerationPage.vue'),
        },
        { path: 'users', name: 'admin-users', component: () => import('@/pages/admin/UsersPage.vue') },
        { path: 'settings', name: 'admin-settings', component: () => import('@/pages/admin/SettingsPage.vue') },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (auth.loading) {
    await auth.fetchMe()
  }

  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.requiresAuthor && !auth.isAuthor) {
    return auth.isLoggedIn ? { name: 'feed' } : { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return auth.isLoggedIn ? { name: 'feed' } : { name: 'login', query: { redirect: to.fullPath } }
  }

  if ((to.name === 'login' || to.name === 'register') && auth.isLoggedIn) {
    return { name: 'feed' }
  }
})

export default router
