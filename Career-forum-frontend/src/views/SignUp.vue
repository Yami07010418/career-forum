<template>
  <div class="auth">
    <div class="card auth-card">
      <div class="auth-brand">
        <span class="brand-mark"><Icon name="briefcase" :size="20" /></span>
        <span class="brand-tag">Career-forum</span>
      </div>
      <h2 class="auth-title">{{ $t("auth.createAccount") }}</h2>
      <p class="auth-sub">{{ $t("auth.signupSub") }}</p>

      <form @submit.prevent="submit">
        <label class="field">
          <span>{{ $t("auth.username") }}</span>
          <input v-model.trim="username" type="text" :placeholder="$t('auth.usernamePlaceholder')" autocomplete="username" />
        </label>
        <label class="field">
          <span>{{ $t("auth.password") }}</span>
          <input v-model="password" type="password" :placeholder="$t('auth.passwordPlaceholder')" autocomplete="new-password" />
        </label>
        <label class="field">
          <span>{{ $t("auth.confirmPassword") }}</span>
          <input v-model="rePassword" type="password" :placeholder="$t('auth.confirmPlaceholder')" autocomplete="new-password" />
        </label>

        <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>

        <button type="submit" class="btn btn-primary submit" :disabled="submitting">
          {{ submitting ? $t("auth.signingUp") : $t("common.signup") }}
        </button>
      </form>

      <p class="auth-switch">
        {{ $t("auth.haveAccount") }}<router-link :to="{ name: 'Login' }">{{ $t("auth.goLogin") }}</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import { errorText } from "@/i18n";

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
        this.errorMsg = this.$t("auth.errFillAll");
        return;
      }
      // 和后端的校验规则保持一致
      if (this.username.length < 2 || this.username.length > 32) {
        this.errorMsg = this.$t("auth.errUsernameLen");
        return;
      }
      if (this.password.length < 6 || this.password.length > 64) {
        this.errorMsg = this.$t("auth.errPasswordLen");
        return;
      }
      if (!/^[\x20-\x7E]+$/.test(this.password)) {
        this.errorMsg = this.$t("auth.errPasswordAscii");
        return;
      }
      if (this.password !== this.rePassword) {
        this.errorMsg = this.$t("auth.errPasswordMismatch");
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
            alert(this.$t("auth.signupSuccess"));
            this.$router.push({ name: "Login" });
          } else {
            // 后端返回的是中文提示，这里按错误码显示当前语言的文字
            this.errorMsg = errorText(res, "auth.errSignupFailed");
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
