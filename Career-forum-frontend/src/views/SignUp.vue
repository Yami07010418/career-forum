<template>
  <div class="auth">
    <div class="card auth-card">
      <div class="auth-brand">
        <span class="brand-mark"><Icon name="briefcase" :size="20" /></span>
        <span class="brand-tag">Career-forum</span>
      </div>
      <h2 class="auth-title">创建账号</h2>
      <p class="auth-sub">加入社区，和同路人一起准备求职</p>

      <form @submit.prevent="submit">
        <label class="field">
          <span>用户名</span>
          <input v-model.trim="username" type="text" placeholder="请输入用户名" autocomplete="username" />
        </label>
        <label class="field">
          <span>密码</span>
          <input v-model="password" type="password" placeholder="请输入密码" autocomplete="new-password" />
        </label>
        <label class="field">
          <span>确认密码</span>
          <input v-model="rePassword" type="password" placeholder="再输入一次密码" autocomplete="new-password" />
        </label>

        <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>

        <button type="submit" class="btn btn-primary submit" :disabled="submitting">
          {{ submitting ? "注册中…" : "注册" }}
        </button>
      </form>

      <p class="auth-switch">
        已经有账号？<router-link :to="{ name: 'Login' }">去登录</router-link>
      </p>
    </div>
  </div>
</template>

<script>
export default {
  name: "SignUp",
  data() {
    return {
      username: "",
      password: "",
      rePassword: "",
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
    },
    rePassword() {
      this.errorMsg = "";
    }
  },
  methods: {
    submit() {
      if (!this.username || !this.password || !this.rePassword) {
        this.errorMsg = "请填写完整的注册信息";
        return;
      }
      // 和后端的校验规则保持一致
      if (this.username.length < 2 || this.username.length > 32) {
        this.errorMsg = "用户名需要 2 到 32 个字符";
        return;
      }
      if (this.password.length < 6 || this.password.length > 64) {
        this.errorMsg = "密码需要 6 到 64 个字符";
        return;
      }
      if (!/^[\x20-\x7E]+$/.test(this.password)) {
        this.errorMsg = "密码只能包含英文字母、数字和英文符号";
        return;
      }
      if (this.password !== this.rePassword) {
        this.errorMsg = "两次输入的密码不一致";
        return;
      }
      this.submitting = true;
      this.$axios({
        method: "post",
        url: "/sign",
        data: JSON.stringify({
          username: this.username,
          password: this.password,
          rePassword: this.rePassword
        })
      })
        .then(res => {
          if (res.code === 1000) {
            alert("注册成功，请登录");
            this.$router.push({ name: "Login" });
          } else {
            // 后端参数校验失败时 msg 是“字段 → 提示”的对象，取第一条显示
            const msg = res.msg && typeof res.msg === "object" ? Object.values(res.msg)[0] : res.msg;
            this.errorMsg = msg || "注册失败，请检查填写内容";
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = "注册请求失败，请检查后端是否启动";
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
