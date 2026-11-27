import Vue from 'vue'
import VueRouter from 'vue-router'
import Home from '../views/Home.vue'
import Content from '../views/Content.vue'
import Publish from '../views/Publish.vue'
import Login from '../views/Login.vue'
import SignUp from '../views/SignUp.vue'
import Favorites from '../views/Favorites.vue'
const originalPush = VueRouter.prototype.push;
VueRouter.prototype.push = function push(location) {
  return originalPush.call(this, location).catch(err => err);
}
import i18n from '../i18n'
Vue.use(VueRouter)

const SITE_NAME = 'Career-forum'

// 当前页面的标题：路由里写的是语言包的 key，帖子详情页会换成帖子标题
let currentTitle = { key: 'pageTitle.home' }

function renderTitle() {
  if (currentTitle.text) {
    document.title = `${currentTitle.text} - ${SITE_NAME}`
  } else if (currentTitle.key && currentTitle.key !== 'pageTitle.home') {
    document.title = `${i18n.t(currentTitle.key)} - ${SITE_NAME}`
  } else {
    document.title = `${SITE_NAME} - ${i18n.t('pageTitle.home')}`
  }
}

// 设置浏览器标签页上的标题，例如“投稿する - Career-forum”
export function setPageTitle(text) {
  currentTitle = { text }
  renderTitle()
}

// 切换语言后重新显示标题
i18n.vm.$watch('locale', renderTitle)

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/post/:id',
    name: 'Content',
    component: Content,
    // 帖子详情页加载完成后，由页面把帖子标题设置成标签页标题
    meta: { title: 'pageTitle.post' }
  },
  {
    path: '/publish',
    name: 'Publish',
    component: Publish,
    meta: { requireAuth: true, title: 'pageTitle.publish' }
  },
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { title: 'pageTitle.login' }
  },
  {
    path: '/signup',
    name: 'SignUp',
    component: SignUp,
    meta: { title: 'pageTitle.signup' }
  },
  {
    path: '/favorites',
    name: 'Favorites',
    component: Favorites,
    meta: { requireAuth: true, title: 'pageTitle.favorites' }
  }
]

const router = new VueRouter({
  mode: 'history',
  base: process.env.BASE_URL,
  routes
})

router.afterEach(to => {
  currentTitle = { key: (to.meta && to.meta.title) || 'pageTitle.home' }
  renderTitle()
})

export default router
