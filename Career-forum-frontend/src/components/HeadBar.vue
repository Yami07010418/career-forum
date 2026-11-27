<template>
  <header class="header">
    <div class="inner">
      <div class="logo" @click="goIndex">
        <span class="logo-mark"><Icon name="briefcase" :size="17" /></span>
        <span class="logo-text">Career-forum</span>
      </div>

      <nav class="nav">
        <router-link to="/" exact class="nav-item">{{ $t("common.home") }}</router-link>
        <router-link to="/publish" class="nav-item">{{ $t("common.publish") }}</router-link>
      </nav>

      <div class="search">
        <Icon name="search" :size="15" class="s-icon" />
        <input
          v-model.trim="keyword"
          type="text"
          class="s-input"
          :placeholder="$t('common.searchPlaceholder')"
          @keyup.enter="doSearch"
        />
        <button v-if="keyword" class="s-clear" :aria-label="$t('common.clearSearch')" @click="clearSearch">
          <Icon name="x" :size="14" />
        </button>
      </div>

      <div class="actions">
        <!-- 语言切换 -->
        <div class="lang-box" ref="lang">
          <button class="lang-btn" :aria-label="$t('common.language')" @click.stop="showLang = !showLang">
            <Icon name="world" :size="16" />
            <span class="lang-name">{{ currentLangName }}</span>
            <Icon name="chevron-down" :size="13" />
          </button>
          <ul v-show="showLang" class="lang-menu">
            <li
              v-for="l in locales"
              :key="l.code"
              :class="{ active: l.code === $i18n.locale }"
              @click="changeLang(l.code)"
            >
              <span>{{ l.name }}</span>
              <Icon v-if="l.code === $i18n.locale" name="check" :size="14" />
            </li>
          </ul>
        </div>

        <template v-if="!isLogin">
          <button class="btn" @click="goLogin">{{ $t("common.login") }}</button>
          <button class="btn btn-primary" @click="goSignUp">{{ $t("common.signup") }}</button>
        </template>
        <div v-else class="user-box">
          <span class="avatar user-avatar">{{ initial }}</span>
          <span class="user-name">{{ currUsername }}</span>
          <Icon name="chevron-down" :size="14" class="caret" />
          <div class="dropdown">
            <router-link :to="{ name: 'Favorites' }"><Icon name="bookmark" :size="15" />{{ $t("common.myFavorites") }}</router-link>
            <a @click="goLogout"><Icon name="logout" :size="15" />{{ $t("common.logout") }}</a>
          </div>
        </div>
      </div>
    </div>
  </header>
</template>

<script>
import { LOCALES, setLocale } from "@/i18n";

export default {
  name: "HeadBar",
  data() {
    return {
      keyword: this.$route.query.q || "",
      showLang: false,
      locales: LOCALES
    };
  },
  created() {
    this.$store.commit("init");
  },
  mounted() {
    document.addEventListener("click", this.closeLang);
  },
  beforeDestroy() {
    document.removeEventListener("click", this.closeLang);
  },
  computed: {
    isLogin() {
      return this.$store.getters.isLogin;
    },
    currUsername() {
      return this.$store.getters.username || "";
    },
    initial() {
      return (this.currUsername || this.$t("common.me")).slice(0, 1).toUpperCase();
    },
    currentLangName() {
      const l = LOCALES.find(x => x.code === this.$i18n.locale);
      return l ? l.name : "";
    }
  },
  watch: {
    "$route.query.q"(q) {
      this.keyword = q || "";
    }
  },
  methods: {
    changeLang(code) {
      setLocale(code);
      this.showLang = false;
    },
    closeLang(e) {
      if (this.$refs.lang && !this.$refs.lang.contains(e.target)) this.showLang = false;
    },
    goIndex() {
      this.$router.push({ name: "Home" });
    },
    goLogin() {
      this.$router.push({ name: "Login" });
    },
    goSignUp() {
      this.$router.push({ name: "SignUp" });
    },
    goLogout() {
      this.$store.commit("logout");
      this.$router.push({ name: "Home" });
    },
    doSearch() {
      const query = this.keyword ? { q: this.keyword } : {};
      this.$router.push({ name: "Home", query });
    },
    clearSearch() {
      this.keyword = "";
      if (this.$route.name === "Home" && this.$route.query.q) {
        this.$router.push({ name: "Home" });
      }
    }
  }
};
</script>

<style scoped lang="less">
.header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
  height: var(--header-h);
  background: var(--card);
  border-bottom: 1px solid var(--line);
}

.inner {
  max-width: 1200px;
  height: 100%;
  margin: 0 auto;
  padding: 0 20px;
  display: flex;
  align-items: center;
  gap: 20px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  flex: none;

  .logo-mark {
    width: 30px;
    height: 30px;
    border-radius: 9px;
    background: var(--acc);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .logo-text {
    font-size: 17px;
    font-weight: 600;
    letter-spacing: 0.5px;
  }
}

.nav {
  display: flex;
  align-items: center;
  gap: 4px;
  height: 100%;

  .nav-item {
    height: 100%;
    display: flex;
    align-items: center;
    padding: 0 10px;
    font-size: 14px;
    color: var(--sub);
    border-bottom: 2px solid transparent;

    &:hover {
      color: var(--text);
    }

    &.router-link-active {
      color: var(--acc);
      font-weight: 500;
      border-bottom-color: var(--acc);
    }
  }
}

.search {
  flex: 1;
  max-width: 460px;
  position: relative;
  display: flex;
  align-items: center;

  .s-icon {
    position: absolute;
    left: 14px;
    color: var(--muted);
    pointer-events: none;
  }

  .s-input {
    width: 100%;
    height: 36px;
    padding: 0 36px 0 38px;
    border-radius: 18px;
    border: 1px solid var(--line);
    background: var(--page);
    outline: none;
    font-size: 13px;
    transition: border-color 0.15s, background 0.15s;

    &::placeholder {
      color: var(--muted);
    }

    &:focus {
      border-color: var(--acc);
      background: #fff;
    }
  }

  .s-clear {
    position: absolute;
    right: 8px;
    width: 22px;
    height: 22px;
    border: none;
    border-radius: 50%;
    background: transparent;
    color: var(--muted);
    display: flex;
    align-items: center;
    justify-content: center;

    &:hover {
      background: var(--chip);
      color: var(--acc);
    }
  }
}

.actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 8px;
  flex: none;
}

.lang-box {
  position: relative;

  .lang-btn {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 34px;
    padding: 0 10px;
    border: 1px solid transparent;
    border-radius: 17px;
    background: transparent;
    color: var(--sub);
    font-size: 13px;

    &:hover {
      background: var(--page);
      color: var(--acc);
    }
  }

  .lang-menu {
    position: absolute;
    top: 40px;
    right: 0;
    z-index: 20;
    min-width: 140px;
    padding: 6px;
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px rgba(24, 35, 58, 0.1);

    li {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 8px 10px;
      border-radius: 6px;
      font-size: 13px;
      cursor: pointer;

      &:hover {
        background: var(--page);
      }

      &.active {
        color: var(--acc);
        background: var(--chip);
      }
    }
  }
}

.user-box {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  height: var(--header-h);
  cursor: pointer;

  .user-avatar {
    width: 30px;
    height: 30px;
    font-size: 13px;
    background: var(--acc);
    color: #fff;
  }

  .user-name {
    font-size: 14px;
    max-width: 120px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .caret {
    color: var(--sub);
  }

  .dropdown {
    display: none;
    position: absolute;
    top: calc(var(--header-h) - 6px);
    right: 0;
    min-width: 140px;
    padding: 6px;
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px rgba(24, 35, 58, 0.1);

    a {
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 8px 10px;
      border-radius: 6px;
      font-size: 13px;
      color: var(--text);

      &:hover {
        background: var(--chip);
        color: var(--acc);
      }
    }
  }

  &:hover .dropdown {
    display: block;
  }
}

@media (max-width: 760px) {
  .nav,
  .lang-name,
  .user-name {
    display: none;
  }
}
</style>
