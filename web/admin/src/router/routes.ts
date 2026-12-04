import type { RouteRecordRaw } from 'vue-router'

/** 静态路由：登录 + Layout 壳 + 首页 + 404。 */
export const constantRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true },
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: () => import('@/views/forgot-password/index.vue'),
    meta: { title: '忘记密码', public: true },
  },
  {
    // 榜单投屏：无侧栏顶栏，需登录
    path: '/oj/contest/rank-board',
    name: 'OjContestRankBoardDisplay',
    component: () => import('@/views/biz/oj/contest/rank-board.vue'),
    meta: { title: '榜单投屏', hidden: true },
  },
  {
    // 滚榜投屏：无侧栏顶栏，需登录
    path: '/oj/contest/scroll-board',
    name: 'OjContestScrollBoardDisplay',
    component: () => import('@/views/biz/oj/contest/scroll-board.vue'),
    meta: { title: '滚榜投屏', hidden: true },
  },
  {
    path: '/',
    name: 'RootLayout',
    component: () => import('@/layout/index.vue'),
    redirect: '/home',
    children: [
      {
        path: 'home',
        name: 'Home',
        component: () => import('@/views/home/index.vue'),
        meta: { title: '首页', affix: true, keepAlive: true, icon: 'Home' },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心' },
      },
      {
        path: 'oj/problem/edit',
        name: 'OjProblemEdit',
        component: () => import('@/views/biz/oj/problem/edit.vue'),
        meta: { title: '编辑题目', hidden: true },
      },
      {
        path: 'oj/problem/testcase',
        name: 'OjProblemTestcase',
        component: () => import('@/views/biz/oj/problem/testcase.vue'),
        meta: { title: '测例管理', hidden: true },
      },
      {
        path: 'oj/problem/debug',
        name: 'OjProblemDebug',
        component: () => import('@/views/biz/oj/problem/debug.vue'),
        meta: { title: '调试自测', hidden: true },
      },
      {
        path: 'oj/contest/edit',
        name: 'OjContestEdit',
        component: () => import('@/views/biz/oj/contest/edit.vue'),
        meta: { title: '竞赛管理', hidden: true },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/exception/not-found.vue'),
    meta: { title: '页面不存在', public: true },
  },
]
