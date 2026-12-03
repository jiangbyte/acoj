import type { RouteRecordRaw } from 'vue-router'

/** 静态路由：登录/注册公开 + Layout 壳（首页公开）+ 用户空间/账号设置需登录 + 404。 */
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
    // 练习提交工作台：独立壳（无站点导航/页脚），整页锁死不滚动
    path: '/problems/:id',
    name: 'ProblemDetail',
    component: () => import('@/views/biz/oj/problem/detail.vue'),
    meta: { title: '题面', public: true },
  },
  {
    // 竞赛提交工作台：独立壳；题面走竞赛模块接口
    path: '/contests/:contestId/problems/:problemId',
    name: 'ContestProblem',
    component: () => import('@/views/biz/oj/contest/problem.vue'),
    meta: { title: '竞赛题面', public: true },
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
        component: () => import('@/views/biz/oj/problem/list.vue'),
        meta: { title: '题库', public: true },
      },
      {
        path: 'contests',
        name: 'Contests',
        component: () => import('@/views/biz/oj/contest/list.vue'),
        meta: { title: '竞赛', public: true },
      },
      {
        path: 'contests/:id',
        name: 'ContestDetail',
        component: () => import('@/views/biz/oj/contest/detail.vue'),
        meta: { title: '竞赛详情', public: true },
      },
      {
        path: 'problems/:id/submit',
        redirect: (to) => `/problems/${to.params.id}`,
      },
      {
        path: 'status',
        name: 'Status',
        component: () => import('@/views/biz/oj/status/list.vue'),
        meta: { title: '评测', public: true },
      },
      {
        path: 'status/:id',
        name: 'StatusDetail',
        component: () => import('@/views/biz/oj/status/detail.vue'),
        meta: { title: '提交详情' },
      },
      {
        path: 'user/:id',
        name: 'UserHome',
        component: () => import('@/views/biz/oj/user/index.vue'),
        meta: { title: '用户主页', public: true },
      },
      {
        path: 'space',
        name: 'UserSpace',
        component: () => import('@/views/space/index.vue'),
        meta: { title: '用户空间' },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '账号设置' },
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
