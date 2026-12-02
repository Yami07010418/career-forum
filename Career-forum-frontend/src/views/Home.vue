<template>
  <div class="home">
    <!-- 左侧：信息流 -->
    <main class="feed">
      <!-- 发帖入口 -->
      <div class="card ask-box">
        <div class="ask-row" @click="goPublish('question')">
          <span class="avatar ask-avatar">{{ userInitial }}</span>
          <div class="ask-input">{{ $t("home.askPlaceholder") }}</div>
        </div>
        <div class="ask-actions">
          <button class="type-btn type-question" @click="goPublish('question')"><Icon name="help" :size="15" />{{ $t("home.ask") }}</button>
          <button class="type-btn type-share" @click="goPublish('share')"><Icon name="pencil" :size="15" />{{ $t("home.shareExp") }}</button>
        </div>
      </div>

      <!-- 类型、排序和社区筛选 -->
      <div class="toolbar">
        <div class="tabs">
          <span
            v-for="t in typeTabs"
            :key="t.key"
            class="tab"
            :class="{ active: typeFilter === t.key }"
            @click="typeFilter = t.key"
          >{{ $t("type." + t.key) }}</span>
          <span class="divider"></span>
          <span class="order" :class="{ active: order === 'time' }" @click="selectOrder('time')">{{ $t("home.latest") }}</span>
          <span class="order" :class="{ active: order === 'score' }" @click="selectOrder('score')">{{ $t("home.hot") }}</span>
        </div>

        <div class="community-select" ref="dropdown">
          <button class="btn select-btn" @click.stop="toggleCommunityList">
            <Icon name="hash" :size="14" />
            {{ selectCommunity.community_id ? communityLabel(selectCommunity) : $t("home.allCommunities") }}
            <Icon name="chevron-down" :size="14" />
          </button>
          <ul v-show="showCommunityList" class="select-menu">
            <li :class="{ active: !selectCommunity.community_id }" @click="chooseCommunity(null)">{{ $t("home.allCommunities") }}</li>
            <li
              v-for="community in communityList"
              :key="community.community_id"
              :class="{ active: selectCommunity.community_id === community.community_id }"
              @click="chooseCommunity(community)"
            >
              {{ communityLabel(community) }}
            </li>
          </ul>
        </div>
      </div>

      <div v-if="keyword" class="search-hint">
        <span>
          {{ $t("home.searchHint", { keyword, total: postList.length, found: displayList.length }) }}
        </span>
        <a @click="clearSearch">{{ $t("home.clear") }}</a>
      </div>

      <!-- 帖子列表 -->
      <div class="card list">
        <article v-for="post in displayList" :key="post.id" class="item">
          <div class="item-meta">
            <span class="type-tag" :class="'tag-' + typeOf(post)">{{ $t("type." + typeOf(post)) }}</span>
            <span v-if="communityName(post)" class="chip">{{ communityName(post) }}</span>
            <span class="time">{{ formatTime(post.create_time) }}</span>
            <!-- 只有后端在帖子数据里返回了 comment_count，才显示回答数和“待解答” -->
            <template v-if="typeOf(post) === 'question' && hasCommentCount(post)">
              <span v-if="commentCount(post)" class="status status-answered">{{ $t("home.answersCount", { n: commentCount(post) }) }}</span>
              <span v-else class="status status-pending">{{ $t("home.pending") }}</span>
            </template>
          </div>

          <h3 class="item-title" @click="goDetail(post.id)">{{ titleOf(post) }}</h3>

          <div class="item-author">
            <span class="avatar author-avatar">{{ (post.author_name || $t("common.anonymous")).slice(0, 1) }}</span>
            <span class="author-name">{{ post.author_name || $t("common.anonymous") }}</span>
            <span v-if="typeOf(post) === 'question'" class="author-action">{{ $t("home.asked") }}</span>
          </div>

          <div v-if="interviewInfo(post).length" class="interview-tags">
            <span v-for="f in interviewInfo(post)" :key="f.key">{{ $t("interview." + f.key) }}: {{ f.value }}</span>
          </div>

          <p
            v-if="excerptOf(post)"
            class="item-excerpt"
            :class="{ short: typeOf(post) === 'question' }"
            @click="goDetail(post.id)"
          >
            {{ excerptOf(post) }}
          </p>

          <!-- 提问帖：有回答就展示第一条，没有就引导回答 -->
          <template v-if="typeOf(post) === 'question'">
            <div v-if="firstAnswer(post)" class="answer-preview" @click="goComments(post.id)">
              <b>{{ $t("home.answerBy", { name: firstAnswer(post).author_name || $t("common.anonymous") }) }}</b>{{ firstAnswer(post).content }}
            </div>
            <div v-else class="answer-cta">
              <button class="btn btn-primary" @click="goComments(post.id)"><Icon name="pencil" :size="13" />{{ $t("home.writeAnswer") }}</button>
              <span v-if="hasCommentCount(post) && !commentCount(post)">{{ $t("home.noAnswerYet") }}</span>
            </div>
          </template>
          <a v-else class="read-more" @click="goDetail(post.id)">{{ $t("common.readMore") }}<Icon name="chevron-right" :size="13" /></a>

          <div class="item-actions">
            <button
              class="like-btn"
              :class="{ liked: liked[post.id] }"
              :aria-label="liked[post.id] ? $t('home.unlike') : $t('home.like')"
              @click="vote(post)"
            >
              <Icon name="thumb-up" :size="15" />
              <span>{{ Math.max(post.vote_num || 0, 0) }}</span>
            </button>
            <button class="like-btn" :aria-label="typeOf(post) === 'question' ? $t('home.viewAnswers') : $t('home.viewComments')" @click="goComments(post.id)">
              <Icon name="message" :size="15" />
              <span>{{ commentCount(post) || (typeOf(post) === "question" ? $t("home.answer") : $t("home.comment")) }}</span>
            </button>
            <button
              class="like-btn"
              :class="{ liked: favorites[post.id] }"
              :aria-label="favorites[post.id] ? $t('home.unfavorite') : $t('home.favorite')"
              @click="toggleFav(post)"
            >
              <Icon name="bookmark" :size="15" />
              <span>{{ favorites[post.id] ? $t("home.favorited") : $t("home.favorite") }}</span>
            </button>
          </div>
        </article>

        <!-- 空状态 -->
        <div v-if="!loading && displayList.length === 0" class="empty">
          <template v-if="needLogin">
            <Icon name="lock" :size="28" />
            <p>{{ $t("home.emptyLogin") }}</p>
            <button class="btn btn-primary" @click="goLogin">{{ $t("common.goLogin") }}</button>
          </template>
          <template v-else-if="keyword">
            <Icon name="search" :size="28" />
            <p>{{ $t("home.emptySearch") }}</p>
          </template>
          <template v-else-if="typeFilter === 'question'">
            <Icon name="help" :size="28" />
            <p>{{ $t("home.emptyQuestion") }}</p>
            <button class="btn btn-primary" @click="goPublish('question')">{{ $t("home.askOne") }}</button>
          </template>
          <template v-else>
            <Icon name="inbox" :size="28" />
            <p>{{ $t("home.emptyAll") }}</p>
            <button class="btn btn-primary" @click="goPublish('share')">{{ $t("home.shareExp") }}</button>
          </template>
        </div>

        <div v-if="postList.length > 0" class="load-more">
          <span v-if="loading">{{ $t("common.loading") }}</span>
          <span v-else-if="noMore" class="no-more">{{ $t("common.noMore") }}</span>
          <a v-else @click="loadMore">{{ $t("common.loadMore") }}<Icon name="chevron-down" :size="13" /></a>
        </div>
        <div v-else-if="loading" class="load-more"><span>{{ $t("common.loading") }}</span></div>
      </div>
    </main>

    <!-- 右侧栏 -->
    <aside class="side">
      <div class="banner">
        <span class="banner-circle big"></span>
        <span class="banner-circle small"></span>
        <h2>{{ $t("home.bannerTitle") }}</h2>
        <p>{{ $t("home.bannerSub") }}</p>
        <div class="banner-stats">
          <div>
            <b>{{ communityList.length || "-" }}</b>
            <span>{{ $t("home.communityCount") }}</span>
          </div>
          <div>
            <b>{{ isLogin ? $t("home.loggedIn") : $t("home.guest") }}</b>
            <span>{{ $t("home.identity") }}</span>
          </div>
        </div>
      </div>

      <div class="card quick">
        <div class="quick-item" @click="goPublish('question')">
          <span class="quick-icon q"><Icon name="help" :size="18" /></span>{{ $t("home.quickAsk") }}
        </div>
        <div class="quick-item" @click="goPublish('share')">
          <span class="quick-icon s"><Icon name="pencil" :size="18" /></span>{{ $t("home.quickShare") }}
        </div>
        <div class="quick-item" @click="scrollTop">
          <span class="quick-icon"><Icon name="arrow-up" :size="18" /></span>{{ $t("home.toTop") }}
        </div>
      </div>

      <div class="card side-card">
        <div class="side-head">
          <span class="side-title"><Icon name="help" :size="16" class="warn" />{{ $t("home.waitingTitle") }}</span>
        </div>
        <ul class="waiting">
          <li v-for="post in waitingQuestions" :key="post.id">
            <span class="w-title" @click="goDetail(post.id)">{{ titleOf(post) }}</span>
            <a class="w-go" @click="goComments(post.id)"><Icon name="pencil" :size="12" />{{ $t("home.goAnswer") }}</a>
          </li>
        </ul>
        <p v-if="waitingQuestions.length === 0" class="side-empty">
          {{ needLogin ? $t("home.loginToView") : $t("home.noWaiting") }}
        </p>
      </div>

      <div class="card side-card">
        <div class="side-head">
          <span class="side-title"><Icon name="flame" :size="16" class="acc" />{{ $t("home.hotTitle") }}</span>
          <div class="mini-tabs">
            <span :class="{ active: hotTab === 'recent' }" @click="hotTab = 'recent'">{{ $t("home.recent") }}</span>
            <span :class="{ active: hotTab === 'all' }" @click="hotTab = 'all'">{{ $t("home.lasting") }}</span>
          </div>
        </div>
        <ol class="rank">
          <li v-for="(post, index) in currentHotList" :key="post.id" @click="goDetail(post.id)">
            <span class="rank-no" :class="{ top: index < 3 }">{{ index + 1 }}</span>
            <span class="rank-title">{{ titleOf(post) }}</span>
          </li>
        </ol>
        <p v-if="currentHotList.length === 0" class="side-empty">
          {{ needLogin ? $t("home.loginToView") : $t("home.noData") }}
        </p>
      </div>

      <div class="card side-card">
        <div class="side-head">
          <span class="side-title">{{ $t("home.communityTitle") }}</span>
        </div>
        <ul class="communities">
          <li
            v-for="community in communityList"
            :key="community.community_id"
            :class="{ active: selectCommunity.community_id === community.community_id }"
            @click="chooseCommunity(community)"
          >
            <span class="c-icon"><Icon :name="community.icon" :size="14" /></span>
            <span class="c-name">{{ communityLabel(community) }}</span>
            <Icon name="chevron-right" :size="14" class="c-arrow" />
          </li>
        </ul>
        <p v-if="communityList.length === 0" class="side-empty">
          {{ needLogin ? $t("home.loginToView") : $t("home.noCommunity") }}
        </p>
      </div>
    </aside>
  </div>
</template>

<script>
import { toggleLike, readLiked } from "@/service/likes";
import { toggleFavorite, readFavorites } from "@/service/favorites";
import { normalizeCommunities, communityLabel, isInterviewCommunity } from "@/service/communities";
import { getPostType, displayTitle, excerptText, parseInterviewInfo } from "@/service/postType";
import { relativeTime } from "@/i18n";

const CODE_SUCCESS = 1000;
const CODE_INVALID_TOKEN = 1006;
const CODE_NEED_LOGIN = 1007;

export default {
  name: "Home",
  data() {
    return {
      order: "time",
      page: 1,
      size: 10,
      postList: [],
      loading: false,
      noMore: false,
      needLogin: false,
      showCommunityList: false,
      selectCommunity: {},
      communityList: [],
      hotPostList1: [],
      hotPostList2: [],
      hotTab: "recent",
      liked: {},
      favorites: {},
      typeFilter: "all",
      typeTabs: [{ key: "all" }, { key: "question" }, { key: "share" }]
    };
  },
  computed: {
    isLogin() {
      return this.$store.getters.isLogin;
    },
    userInitial() {
      const name = this.$store.getters.username;
      return name ? name.slice(0, 1).toUpperCase() : this.$t("common.me");
    },
    keyword() {
      return (this.$route.query.q || "").trim();
    },
    displayList() {
      let list = this.postList;
      if (this.typeFilter !== "all") {
        list = list.filter(p => getPostType(p) === this.typeFilter);
      }
      if (!this.keyword) return list;
      const k = this.keyword.toLowerCase();
      return list.filter(
        p => (p.title || "").toLowerCase().includes(k) || (p.content || "").toLowerCase().includes(k)
      );
    },
    waitingQuestions() {
      return this.postList
        .filter(p => getPostType(p) === "question" && this.hasCommentCount(p) && !this.commentCount(p))
        .slice(0, 5);
    },
    currentHotList() {
      return this.hotTab === "recent" ? this.hotPostList2 : this.hotPostList1;
    }
  },
  methods: {
    isAuthError(code) {
      return code === CODE_NEED_LOGIN || code === CODE_INVALID_TOKEN;
    },
    fetchPosts(reset) {
      if (reset) {
        this.page = 1;
        this.noMore = false;
      }
      this.loading = true;
      const params = { page: this.page, size: this.size, order: this.order };
      if (this.selectCommunity.community_id) {
        params.community_id = this.selectCommunity.community_id;
      }
      this.$axios({ method: "get", url: "/posts2", params })
        .then(response => {
          if (response.code === CODE_SUCCESS) {
            const list = response.data || [];
            this.postList = reset ? list : this.postList.concat(list);
            this.noMore = list.length < this.size;
            this.needLogin = false;
          } else {
            if (this.isAuthError(response.code)) this.needLogin = true;
            if (reset) this.postList = [];
            this.noMore = true;
            console.log(response.msg);
          }
        })
        .catch(error => {
          console.error(error);
        })
        .finally(() => {
          this.loading = false;
        });
    },
    loadMore() {
      if (this.loading || this.noMore) return;
      this.page += 1;
      this.fetchPosts(false);
    },
    selectOrder(order) {
      if (this.order === order) return;
      this.order = order;
      this.fetchPosts(true);
    },
    toggleCommunityList() {
      this.showCommunityList = !this.showCommunityList;
    },
    handleClickOutside(event) {
      const dropdown = this.$refs.dropdown;
      if (dropdown && !dropdown.contains(event.target)) {
        this.showCommunityList = false;
      }
    },
    chooseCommunity(community) {
      this.selectCommunity = community || {};
      this.showCommunityList = false;
      this.fetchPosts(true);
    },
    getCommunityList() {
      this.$axios({ method: "get", url: "/community" })
        .then(response => {
          if (response.code === CODE_SUCCESS) {
            this.communityList = normalizeCommunities(response.data);
          } else if (this.isAuthError(response.code)) {
            this.needLogin = true;
          }
        })
        .catch(error => console.error(error));
    },
    getHotList(url, key) {
      this.$axios({ method: "get", url })
        .then(response => {
          if (response.code === CODE_SUCCESS) {
            this[key] = (response.data || []).slice(0, 5);
          }
        })
        .catch(error => console.error(error));
    },
    communityOf(post) {
      return post.community_detail || { community_name: post.community_name };
    },
    communityName(post) {
      return communityLabel(this.communityOf(post));
    },
    communityLabel(community) {
      return communityLabel(community);
    },
    formatTime(t) {
      return relativeTime(t);
    },
    goPublish(type) {
      this.$router.push({ name: "Publish", query: type ? { type } : {} });
    },
    goLogin() {
      this.$router.push({ name: "Login", query: { redirect: this.$route.fullPath } });
    },
    goDetail(id) {
      this.$router.push({ name: "Content", params: { id } });
    },
    clearSearch() {
      this.$router.push({ name: "Home" });
    },
    scrollTop() {
      window.scrollTo({ top: 0, behavior: "smooth" });
    },
    typeOf(post) {
      return getPostType(post);
    },
    titleOf(post) {
      return displayTitle(post);
    },
    excerptOf(post) {
      return excerptText(post.content);
    },
    interviewInfo(post) {
      if (getPostType(post) !== "share" || !isInterviewCommunity(this.communityOf(post))) return [];
      return parseInterviewInfo(post.content);
    },
    // 评论数和第一条回答由后端在帖子数据里返回（comment_count、first_comment）。
    // 后端还没返回时，列表里就不显示这些信息，进入帖子详情页能看到全部评论
    hasCommentCount(post) {
      return post.comment_count !== undefined && post.comment_count !== null;
    },
    commentCount(post) {
      return Number(post.comment_count) || 0;
    },
    firstAnswer(post) {
      return post.first_comment || null;
    },
    goComments(id) {
      this.$router.push({ name: "Content", params: { id }, hash: "#comments" });
    },
    toggleFav(post) {
      if (!this.isLogin) {
        this.goLogin();
        return;
      }
      const id = String(post.id);
      if (toggleFavorite(post)) this.$set(this.favorites, id, true);
      else this.$delete(this.favorites, id);
    },
    vote(post) {
      if (!this.isLogin) {
        this.goLogin();
        return;
      }
      const id = String(post.id);
      toggleLike(post, nowLiked => {
        if (nowLiked) this.$set(this.liked, id, true);
        else this.$delete(this.liked, id);
      });
    }
  },
  mounted() {
    this.liked = readLiked();
    this.favorites = readFavorites();
    this.fetchPosts(true);
    this.getCommunityList();
    this.getHotList("/hotposts", "hotPostList1");
    this.getHotList("/recentlyhotposts", "hotPostList2");
    document.addEventListener("click", this.handleClickOutside);
  },
  beforeDestroy() {
    document.removeEventListener("click", this.handleClickOutside);
  }
};
</script>

<style lang="less" scoped>
.home {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.feed {
  flex: 1;
  min-width: 0;
}

.side {
  width: 290px;
  flex: none;
  position: sticky;
  top: calc(var(--header-h) + 20px);
}

/* 提问框 */
.ask-box {
  padding: 16px 18px;
  margin-bottom: 14px;

  .ask-row {
    display: flex;
    align-items: center;
    gap: 12px;
    cursor: pointer;
  }

  .ask-avatar {
    width: 36px;
    height: 36px;
    font-size: 14px;
  }

  .ask-input {
    flex: 1;
    height: 38px;
    line-height: 38px;
    padding: 0 14px;
    border-radius: 8px;
    background: var(--page);
    color: var(--muted);
    font-size: 14px;
    transition: background 0.15s;
  }

  .ask-row:hover .ask-input {
    background: var(--chip);
  }

  .ask-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 12px;
    padding-left: 48px;
  }
}

.type-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 16px;
  border: none;
  border-radius: 16px;
  font-size: 13px;
  transition: filter 0.15s;

  &:hover {
    filter: brightness(0.96);
  }

  &.type-question {
    background: var(--q-bg);
    color: var(--q-text);
  }

  &.type-share {
    background: var(--s-bg);
    color: var(--s-text);
  }
}

/* 工具栏 */
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.tabs {
  display: flex;
  align-items: center;
  gap: 6px;

  .divider {
    width: 1px;
    height: 16px;
    margin: 0 6px;
    background: var(--line);
  }

  .order {
    padding: 4px 6px;
    font-size: 13px;
    color: var(--sub);
    cursor: pointer;

    &:hover,
    &.active {
      color: var(--acc);
    }

    &.active {
      font-weight: 500;
    }
  }

  .tab {
    padding: 6px 16px;
    border-radius: 16px;
    font-size: 13px;
    color: var(--sub);
    background: var(--card);
    border: 1px solid var(--line);
    cursor: pointer;
    transition: all 0.15s;

    &:hover {
      color: var(--acc);
    }

    &.active {
      background: var(--acc);
      border-color: var(--acc);
      color: #fff;
    }
  }
}

.community-select {
  position: relative;

  .select-btn {
    height: 32px;
    font-size: 13px;
  }

  .select-menu {
    position: absolute;
    right: 0;
    top: 38px;
    z-index: 5;
    min-width: 180px;
    max-height: 300px;
    overflow-y: auto;
    padding: 6px;
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px rgba(24, 35, 58, 0.1);

    li {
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

.search-hint {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  padding: 8px 14px;
  border-radius: 8px;
  background: var(--chip);
  color: var(--chip-text);
  font-size: 13px;

  a {
    cursor: pointer;
    text-decoration: underline;
  }
}

/* 帖子列表 */
.list {
  overflow: hidden;
}

.item {
  padding: 18px 20px;

  & + .item {
    border-top: 1px solid var(--line);
  }

  .item-meta {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;

    .time {
      font-size: 12px;
      color: var(--muted);
    }
  }

  .item-title {
    font-size: 17px;
    font-weight: 600;
    line-height: 1.45;
    margin-bottom: 10px;
    cursor: pointer;
    word-break: break-word;

    &:hover {
      color: var(--acc);
    }
  }

  .item-author {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
    font-size: 13px;

    .author-avatar {
      width: 22px;
      height: 22px;
      font-size: 11px;
    }

    .author-name {
      font-weight: 500;
    }
  }

  .type-tag {
    font-size: 12px;
    line-height: 18px;
    padding: 1px 7px;
    border-radius: 4px;

    &.tag-question {
      background: var(--q-bg);
      color: var(--q-text);
    }

    &.tag-share {
      background: var(--s-bg);
      color: var(--s-text);
    }
  }

  .status {
    margin-left: auto;
    font-size: 12px;
    line-height: 18px;
    padding: 1px 9px;
    border-radius: 10px;

    &.status-pending {
      background: var(--danger-bg);
      color: var(--danger);
    }

    &.status-answered {
      background: var(--s-bg);
      color: var(--s-text);
    }
  }

  .author-action {
    font-size: 13px;
    color: var(--muted);
  }

  .interview-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 8px;

    span {
      font-size: 12px;
      padding: 1px 8px;
      border: 1px solid var(--line);
      border-radius: 4px;
      color: var(--sub);
    }
  }

  .answer-preview {
    margin-top: 10px;
    padding: 10px 14px;
    border-radius: 8px;
    background: #f6f8fc;
    font-size: 13px;
    line-height: 1.7;
    color: var(--text-2);
    cursor: pointer;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;

    b {
      font-weight: 500;
      color: var(--text);
    }

    &:hover {
      background: var(--chip);
    }
  }

  .answer-cta {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 10px;
    font-size: 12px;
    color: var(--muted);

    .btn {
      height: 30px;
      padding: 0 14px;
    }
  }

  .item-excerpt.short {
    -webkit-line-clamp: 2;
  }

  .item-excerpt {
    font-size: 14px;
    line-height: 1.75;
    color: var(--text-2);
    cursor: pointer;
    white-space: pre-line;
    word-break: break-word;
    display: -webkit-box;
    -webkit-line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .read-more {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    margin-top: 4px;
    font-size: 13px;
    color: var(--acc);
    cursor: pointer;
  }

  .item-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 12px;
    margin-left: -8px;
  }
}

.like-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 28px;
  padding: 0 8px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--muted);
  font-size: 13px;
  transition: background 0.15s, color 0.15s;

  &:hover {
    background: var(--chip);
    color: var(--acc);
  }

  &.liked {
    color: var(--acc);

    .icon {
      fill: var(--chip);
    }
  }

  &:active .icon {
    transform: scale(1.2);
  }

  .icon {
    transition: transform 0.15s;
  }
}

.empty {
  padding: 56px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: var(--muted);
  font-size: 14px;

  p {
    color: var(--sub);
  }
}

.load-more {
  border-top: 1px solid var(--line);
  padding: 12px;
  text-align: center;
  font-size: 13px;
  color: var(--sub);

  a {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    color: var(--acc);
    cursor: pointer;
  }

  .no-more {
    color: var(--muted);
  }
}

/* 右侧栏 */
.banner {
  position: relative;
  overflow: hidden;
  margin-bottom: 14px;
  padding: 18px;
  border-radius: var(--radius);
  background: var(--acc);
  color: #fff;

  h2,
  p,
  .banner-stats {
    position: relative;
  }

  h2 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 4px;
  }

  p {
    font-size: 12px;
    opacity: 0.9;
    margin-bottom: 14px;
  }

  .banner-circle {
    position: absolute;
    border-radius: 50%;
    background: var(--acc-soft);

    &.big {
      right: -30px;
      top: -30px;
      width: 120px;
      height: 120px;
    }

    &.small {
      right: 60px;
      bottom: -36px;
      width: 70px;
      height: 70px;
      opacity: 0.6;
    }
  }

  .banner-stats {
    display: flex;
    gap: 28px;

    div {
      display: flex;
      flex-direction: column;
    }

    b {
      font-size: 17px;
      font-weight: 600;
    }

    span {
      font-size: 11px;
      opacity: 0.85;
    }
  }
}

.quick {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  padding: 14px 8px;
  margin-bottom: 14px;

  .quick-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--sub);
    cursor: pointer;

    &:hover {
      color: var(--acc);

      .quick-icon {
        background: var(--acc);
        color: #fff;
      }
    }
  }

  .quick-icon {
    width: 38px;
    height: 38px;
    border-radius: 50%;
    background: var(--chip);
    color: var(--acc);
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background 0.15s, color 0.15s;

    &.q {
      background: var(--q-bg);
      color: var(--q-text);
    }

    &.s {
      background: var(--s-bg);
      color: var(--s-text);
    }
  }
}

.side-card {
  padding: 14px 16px;
  margin-bottom: 14px;

  .side-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
  }

  .side-title {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 14px;
    font-weight: 600;

    .acc {
      color: var(--acc);
    }

    .warn {
      color: var(--q-text);
    }
  }

  .mini-tabs {
    display: flex;
    gap: 2px;
    padding: 2px;
    border-radius: 6px;
    background: var(--page);

    span {
      padding: 2px 10px;
      border-radius: 4px;
      font-size: 12px;
      color: var(--sub);
      cursor: pointer;

      &.active {
        background: var(--card);
        color: var(--acc);
      }
    }
  }

  .side-empty {
    padding: 10px 0 4px;
    font-size: 12px;
    color: var(--muted);
    text-align: center;
  }
}

.waiting li {
  padding: 8px 0;
  font-size: 13px;
  line-height: 1.5;

  & + li {
    border-top: 1px solid var(--line);
  }

  .w-title {
    display: block;
    cursor: pointer;

    &:hover {
      color: var(--acc);
    }
  }

  .w-go {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    margin-top: 2px;
    font-size: 12px;
    color: var(--acc);
    cursor: pointer;
  }
}

.rank li {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 8px 0;
  font-size: 13px;
  cursor: pointer;

  & + li {
    border-top: 1px solid var(--line);
  }

  &:hover .rank-title {
    color: var(--acc);
  }

  .rank-no {
    width: 18px;
    height: 18px;
    margin-top: 1px;
    flex: none;
    border-radius: 4px;
    background: var(--chip);
    color: var(--chip-text);
    font-size: 11px;
    line-height: 18px;
    text-align: center;

    &.top {
      background: var(--acc);
      color: #fff;
    }
  }

  .rank-title {
    line-height: 1.5;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
}

.communities li {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 0;
  font-size: 13px;
  cursor: pointer;

  & + li {
    border-top: 1px solid var(--line);
  }

  .c-icon {
    width: 26px;
    height: 26px;
    border-radius: 7px;
    background: var(--chip);
    color: var(--chip-text);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .c-name {
    flex: 1;
  }

  .c-arrow {
    color: var(--muted);
  }

  &:hover,
  &.active {
    color: var(--acc);
  }
}

@media (max-width: 900px) {
  .home {
    flex-direction: column;
    padding: 12px;
  }

  .side {
    position: static;
    width: 100%;
  }
}
</style>
