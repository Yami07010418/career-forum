import Vue from 'vue'
import App from './App.vue'
import router from './router'
import store from './store'
import axios from './service/api'
import Icon from './components/Icon.vue'
import i18n from './i18n'

Vue.prototype.$axios = axios;
Vue.config.productionTip = false
Vue.component('Icon', Icon)

router.beforeEach((to, from, next) => {
  const loggedIn = !!localStorage.getItem("loginResult");

  // 已登录时不再进入登录页
  if (to.path === '/login' && loggedIn) {
    next({ path: '/' });
    return;
  }

  // 需要登录的页面，未登录则跳到登录页，并记下原本要去的地址
  if (to.meta.requireAuth && !loggedIn) {
    next({ path: '/login', query: { redirect: to.fullPath } });
    return;
  }

  next();
})

new Vue({
  router,
  store,
  i18n,
  render: h => h(App)
}).$mount('#app')
