import axios from 'axios';
import store from '../store';
import i18n from '../i18n';

axios.defaults.baseURL = "/api/v1/";

const CODE_INVALID_TOKEN = 1006;

axios.interceptors.request.use((config) => {
  let loginResult = null;
  try {
    loginResult = JSON.parse(localStorage.getItem("loginResult"));
  } catch (e) {
    loginResult = null;
  }
  if (loginResult && loginResult.token) {
    config.headers.Authorization = `Bearer ${loginResult.token}`;
  }
  return config;
}, (error) => {
  return Promise.reject(error);
});

// 登录已过期或 token 无效：清掉本地登录状态，跳到登录页（只跳一次）
let redirecting = false;
function handleInvalidToken() {
  if (!localStorage.getItem("loginResult")) return;
  store.commit("logout");
  if (redirecting || window.location.pathname === "/login") return;
  redirecting = true;
  alert(i18n.t("errors.1006"));
  const redirect = encodeURIComponent(window.location.pathname + window.location.search);
  window.location.href = `/login?redirect=${redirect}`;
}

axios.interceptors.response.use(
  response => {
    const data = response.data;
    if (data && data.code === CODE_INVALID_TOKEN) {
      handleInvalidToken();
    }
    return data;
  },
  (error) => {
    // 网络错误或后端没启动：交给各页面的 catch 处理，不再悄悄吞掉
    console.error('request error', error);
    return Promise.reject(error);
  }
);

export default axios;
