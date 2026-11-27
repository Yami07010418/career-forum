<template>
  <div class="auth">
    <div class="card auth-card">
      <div class="auth-brand">
        <span class="brand-mark"><Icon name="briefcase" :size="20" /></span>
        <span class="brand-tag">Career-forum</span>
      </div>
      <h2 class="auth-title">{{ $t("auth.welcome") }}</h2>
      <p class="auth-sub">{{ $t("auth.loginSub") }}</p>

      <form @submit.prevent="submit">
        <label class="field">
          <span>{{ $t("auth.username") }}</span>
          <input v-model.trim="username" type="text" :placeholder="$t('auth.usernamePlaceholder')" autocomplete="username" />
        </label>
        <label class="field">
          <span>{{ $t("auth.password") }}</span>
          <input v-model="password" type="password" :placeholder="$t('auth.passwordPlaceholder')" autocomplete="current-password" />
        </label>

        <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>

        <button type="submit" class="btn btn-primary submit" :disabled="submitting">
          {{ submitting ? $t("auth.loggingIn") : $t("common.login") }}
        </button>
      </form>

      <p class="auth-switch">
        {{ $t("auth.noAccount") }}<router-link :to="{ name: 'SignUp' }">{{ $t("auth.goSignup") }}</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import { errorText } from "@/i18n";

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
        this.errorMsg = this.$t("auth.errEnterBoth");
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
            this.errorMsg = errorText(res, "auth.errLoginFailed");
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = this.$t("auth.errRequest");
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
