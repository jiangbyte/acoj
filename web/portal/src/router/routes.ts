import type { RouteRecordRaw } from 'vue-router'

/** 静态路由：登录/注册公开 + Layout 壳（首页公开）+ 个人中心需登录 + 404。 */
export const constantRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true },
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/register/index.vue'),
    meta: { title: '注册', public: true },
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: () => import('@/views/forgot-password/index.vue'),
    meta: { title: '忘记密码', public: true },
  },
  {
    // 题目工作台：独立壳（无站点导航/页脚），整页锁死不滚动
    path: '/problems/:id',
    name: 'ProblemDetail',
    component: () => import('@/views/oj/problem/detail.vue'),
    meta: { title: '题面', public: true },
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
        meta: { title: '首页', public: true },
      },
      {
        path: 'problems',
        name: 'Problems',
        component: () => import('@/views/oj/problem/list.vue'),
        meta: { title: '题库', public: true },
      },
      {
        path: 'problems/:id/submit',
        redirect: (to) => `/problems/${to.params.id}`,
      },
      {
        path: 'status',
        name: 'Status',
        component: () => import('@/views/oj/status/list.vue'),
        meta: { title: '评测', public: true },
      },
      {
        path: 'status/:id',
        name: 'StatusDetail',
        component: () => import('@/views/oj/status/detail.vue'),
        meta: { title: '提交详情' },
      },
      {
        path: 'user/:id',
        name: 'UserHome',
        component: () => import('@/views/oj/user/index.vue'),
        meta: { title: '用户主页', public: true },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心' },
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
