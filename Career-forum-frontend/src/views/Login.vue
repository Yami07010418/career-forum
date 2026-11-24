<template>
  <div class="auth">
    <div class="card auth-card">
      <div class="auth-brand">
        <span class="brand-mark"><Icon name="briefcase" :size="20" /></span>
        <span class="brand-tag">Career-forum</span>
      </div>
      <h2 class="auth-title">欢迎回来</h2>
      <p class="auth-sub">登录后参与讨论、发布问题和面经</p>

      <form @submit.prevent="submit">
        <label class="field">
          <span>用户名</span>
          <input v-model.trim="username" type="text" placeholder="请输入用户名" autocomplete="username" />
        </label>
        <label class="field">
          <span>密码</span>
          <input v-model="password" type="password" placeholder="请输入密码" autocomplete="current-password" />
        </label>

        <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>

        <button type="submit" class="btn btn-primary submit" :disabled="submitting">
          {{ submitting ? "登录中…" : "登录" }}
        </button>
      </form>

      <p class="auth-switch">
        还没有账号？<router-link :to="{ name: 'SignUp' }">去注册</router-link>
      </p>
    </div>
  </div>
</template>

<script>
export default {
  name: "Login",
  data() {
    return {
      username: "",
      password: "",
      errorMsg: "",
      submitting: false
    };
  },
  watch: {
    username() {
      this.errorMsg = "";
    },
    password() {
      this.errorMsg = "";
    }
  },
  methods: {
    submit() {
      if (!this.username || !this.password) {
        this.errorMsg = "请输入用户名和密码";
        return;
      }
      this.submitting = true;
      this.$axios({
        method: "post",
        url: "/login",
        data: JSON.stringify({
          username: this.username,
          password: this.password
        })
      })
        .then(res => {
          if (res.code === 1000) {
            localStorage.setItem("loginResult", JSON.stringify(res.data));
            this.$store.commit("login", res.data);
            this.$router.push({ path: this.$route.query.redirect || "/" });
          } else {
            this.errorMsg = res.msg || "登录失败";
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = "登录请求失败，请检查后端是否启动";
        })
        .finally(() => {
          this.submitting = false;
        });
    }
  }
};
</script>

<style lang="less" scoped>
@import "../assets/css/auth.less";
</style>
