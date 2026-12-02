<template>
  <div class="detail">
    <main class="main">
      <a class="back" @click="goBack"><Icon name="chevron-left" :size="16" />{{ $t("common.back") }}</a>

      <div v-if="loading" class="card state">{{ $t("common.loading") }}</div>

      <div v-else-if="errorMsg" class="card state">
        <Icon name="inbox" :size="28" />
        <p>{{ errorMsg }}</p>
        <button v-if="needLogin" class="btn btn-primary" @click="goLogin">{{ $t("common.goLogin") }}</button>
      </div>

      <article v-else class="card post">
        <div class="post-meta">
          <span class="type-tag" :class="isQuestion ? 'tag-question' : 'tag-share'">{{ isQuestion ? $t("type.question") : $t("type.share") }}</span>
          <span v-if="communityName" class="chip">{{ communityName }}</span>
          <span class="time"><Icon name="clock" :size="13" />{{ formatTime(post.create_time) }}</span>
        </div>

        <h1 class="post-title">{{ title }}</h1>

        <div class="post-author">
          <span class="avatar author-avatar">{{ (post.author_name || $t("common.anonymous")).slice(0, 1) }}</span>
          <span class="author-name">{{ post.author_name || $t("common.anonymous") }}</span>
          <span v-if="isQuestion" class="author-action">{{ $t("post.asked") }}</span>
        </div>

        <div v-if="interviewInfo.length" class="interview-tags">
          <span v-for="f in interviewInfo" :key="f.key">{{ $t("interview." + f.key) }}: {{ f.value }}</span>
        </div>

        <div class="post-content">{{ post.content }}</div>

        <div class="post-actions">
          <button
            class="like-btn"
            :class="{ liked: liked }"
            :aria-label="liked ? $t('home.unlike') : $t('home.like')"
            @click="vote"
          >
            <Icon name="thumb-up" :size="17" />
            <span>{{ Math.max(post.vote_num || 0, 0) }}</span>
          </button>
          <button
            class="like-btn"
            :class="{ liked: favorited }"
            :aria-label="favorited ? $t('home.unfavorite') : $t('home.favorite')"
            @click="toggleFav"
          >
            <Icon name="bookmark" :size="17" />
            <span>{{ favorited ? $t("home.favorited") : $t("home.favorite") }}</span>
          </button>
          <a class="like-btn" href="#comments">
            <Icon name="message" :size="17" />
            <span>{{ commentButtonText }}</span>
          </a>
        </div>
      </article>

      <section v-if="!loading && !errorMsg" id="comments" class="card comments">
        <h3 class="comments-title">
          {{ word }} <span class="count">{{ comments.length }}</span>
        </h3>

        <div v-if="isLogin" class="comment-form">
          <span class="avatar me-avatar">{{ myInitial }}</span>
          <div class="form-body">
            <textarea
              v-model="newComment"
              rows="3"
              :maxlength="commentMax"
              :placeholder="isQuestion ? $t('post.answerPlaceholder') : $t('post.commentPlaceholder')"
              @keydown.ctrl.enter="submitComment"
            ></textarea>
            <div class="form-foot">
              <span class="hint">{{ $t("post.sendHint", { len: newComment.length, max: commentMax }) }}</span>
              <button class="btn btn-primary" :disabled="!newComment.trim() || submittingComment" @click="submitComment">{{ $t("post.submit", { word }) }}</button>
            </div>
            <div v-if="commentError" class="form-error">{{ commentError }}</div>
          </div>
        </div>
        <div v-else class="comment-login">
          <span>{{ isQuestion ? $t("post.loginToAnswer") : $t("post.loginToComment") }}</span>
          <button class="btn btn-primary" @click="goLogin">{{ $t("common.goLogin") }}</button>
        </div>

        <ul v-if="comments.length" class="comment-list">
          <li v-for="c in comments" :key="c.id" class="comment">
            <span class="avatar c-avatar">{{ nameOf(c).slice(0, 1).toUpperCase() }}</span>
            <div class="c-body">
              <div class="c-head">
                <span class="c-name">{{ nameOf(c) }}</span>
                <span v-if="isPostAuthor(c)" class="chip c-tag">{{ $t("post.authorTag") }}</span>
                <span v-if="c.create_time" class="c-time">{{ relativeTime(c.create_time) }}</span>
                <button v-if="deleteSupported && c.author_id === myId" class="c-del" :aria-label="$t('post.deleteLabel', { word })" @click="removeComment(c)">
                  <Icon name="trash" :size="14" />{{ $t("common.delete") }}
                </button>
              </div>
              <p class="c-content">{{ c.content }}</p>
            </div>
          </li>
        </ul>
        <p v-else class="comment-empty">{{ isQuestion ? $t("post.emptyAnswers") : $t("post.emptyComments") }}</p>
      </section>
    </main>

    <aside class="side">
      <div v-if="post.community_detail" class="card side-card">
        <div class="community-head">
          <span class="c-icon"><Icon :name="communityIconName" :size="18" /></span>
          <div>
            <div class="c-name">{{ communityName }}</div>
            <div v-if="post.community_detail.create_time" class="c-date">
              {{ $t("post.createdAt", { date: formatDate(post.community_detail.create_time) }) }}
            </div>
          </div>
        </div>
        <p v-if="communityIntro" class="c-intro">
          {{ communityIntro }}
        </p>
      </div>

      <div class="card side-card">
        <p class="side-text">{{ $t("post.sideText") }}</p>
        <button class="btn btn-primary full" @click="goPublish"><Icon name="pencil" :size="14" />{{ $t("post.publishPost") }}</button>
      </div>
    </aside>
  </div>
</template>

<script>
import { toggleLike, isLiked } from "@/service/likes";
import { toggleFavorite, isFavorite } from "@/service/favorites";
import { getComments, addComment, deleteComment, DELETE_SUPPORTED } from "@/service/comments";
import { communityLabel, communityIcon, communityIntro, isInterviewCommunity } from "@/service/communities";
import { getPostType, displayTitle, parseInterviewInfo } from "@/service/postType";
import { relativeTime, formatDate, formatDateTime } from "@/i18n";
import { setPageTitle } from "@/router";

export default {
  name: "Content",
  data() {
    return {
      post: {},
      loading: true,
      errorMsg: "",
      needLogin: false,
      liked: false,
      favorited: false,
      comments: [],
      commentsLoaded: false,
      deleteSupported: DELETE_SUPPORTED,
      submittingComment: false,
      newComment: "",
      commentMax: 500,
      commentError: ""
    };
  },
  computed: {
    isLogin() {
      return this.$store.getters.isLogin;
    },
    myId() {
      return String(this.$store.getters.userID);
    },
    myInitial() {
      const name = this.$store.getters.username;
      return name ? name.slice(0, 1).toUpperCase() : this.$t("common.me");
    },
    isQuestion() {
      return getPostType(this.post) === "question";
    },
    word() {
      return this.isQuestion ? this.$t("post.answerWord") : this.$t("post.commentWord");
    },
    title() {
      return displayTitle(this.post);
    },
    interviewInfo() {
      if (this.isQuestion || !isInterviewCommunity(this.post.community_detail)) return [];
      return parseInterviewInfo(this.post.content);
    },
    communityIconName() {
      return communityIcon(this.post.community_detail);
    },
    communityName() {
      return this.post.community_detail ? communityLabel(this.post.community_detail) : "";
    },
    communityIntro() {
      return this.post.community_detail ? communityIntro(this.post.community_detail) : "";
    },
    commentButtonText() {
      const n = this.comments.length;
      if (n) return this.isQuestion ? this.$t("post.answersCount", { n }) : this.$t("post.commentsCount", { n });
      return this.isQuestion ? this.$t("post.writeAnswer") : this.$t("post.commentWord");
    }
  },
  methods: {
    getPostDetail() {
      this.loading = true;
      this.errorMsg = "";
      this.$axios({ method: "get", url: "/post/" + this.$route.params.id })
        .then(response => {
          if (response.code === 1000 && response.data) {
            this.post = response.data;
            setPageTitle(displayTitle(response.data));
            this.liked = isLiked(response.data.id);
            this.favorited = isFavorite(response.data.id);
            this.loadComments();
          } else {
            this.needLogin = response.code === 1006 || response.code === 1007;
            this.errorMsg = this.needLogin ? this.$t("post.loginToView") : this.$t("post.notFound");
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = this.$t("post.loadFailed");
        })
        .finally(() => {
          this.loading = false;
        });
    },
    toggleFav() {
      if (!this.isLogin) {
        this.goLogin();
        return;
      }
      this.favorited = toggleFavorite(this.post);
    },
    // 从服务器获取评论，所有人发的评论都能看到
    loadComments() {
      return getComments(this.post.id)
        .then(list => {
          this.comments = list;
          this.commentError = "";
          // 从首页点“评论”进来时，数据加载完再滚动到评论区
          if (!this.commentsLoaded && this.$route.hash === "#comments") {
            this.$nextTick(() => {
              const el = document.getElementById("comments");
              if (el) el.scrollIntoView({ behavior: "smooth" });
            });
          }
        })
        .catch(err => {
          this.commentError = err.message || this.$t("errors.unknown");
        })
        .finally(() => {
          this.commentsLoaded = true;
        });
    },
    submitComment() {
      if (!this.newComment.trim() || this.submittingComment) return;
      this.submittingComment = true;
      addComment(this.post.id, this.newComment)
        .then(() => {
          this.newComment = "";
          this.commentError = "";
          // 后端发表成功后不返回评论内容，重新从服务器取一遍
          return this.loadComments();
        })
        .catch(err => {
          this.commentError = err.message || this.$t("errors.unknown");
        })
        .finally(() => {
          this.submittingComment = false;
        });
    },
    removeComment(c) {
      if (!window.confirm(this.$t("post.deleteConfirm", { word: this.word }))) return;
      deleteComment(c.id)
        .then(() => {
          this.comments = this.comments.filter(x => x.id !== c.id);
        })
        .catch(err => alert(err.message || this.$t("errors.unknown")));
    },
    // 评论作者的显示名：后端返回了就用后端的；没返回时，自己的评论显示自己的用户名
    nameOf(c) {
      if (c.author_name) return c.author_name;
      if (this.isLogin && c.author_id === this.myId) return this.$store.getters.username || this.$t("common.me");
      return this.$t("common.anonymous");
    },
    // 评论是不是帖子作者发的。帖子里的 author_id 是 18 位数字，浏览器会丢精度，所以用名字比较
    isPostAuthor(c) {
      return !!this.post.author_name && this.nameOf(c) === this.post.author_name;
    },
    relativeTime(ts) {
      return relativeTime(ts);
    },
    vote() {
      if (!this.$store.getters.isLogin) {
        this.goLogin();
        return;
      }
      toggleLike(this.post, nowLiked => {
        this.liked = nowLiked;
      });
    },
    formatTime(t) {
      return formatDateTime(t);
    },
    formatDate(t) {
      return formatDate(t);
    },
    goBack() {
      if (window.history.length > 1) {
        this.$router.back();
      } else {
        this.$router.push({ path: "/" });
      }
    },
    goLogin() {
      this.$router.push({ name: "Login", query: { redirect: this.$route.fullPath } });
    },
    goPublish() {
      this.$router.push({ name: "Publish" });
    }
  },
  watch: {
    "$route.params.id"() {
      this.getPostDetail();
    }
  },
  mounted() {
    this.getPostDetail();
  }
};
</script>

<style lang="less" scoped>
.detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.main {
  flex: 1;
  min-width: 0;
}

.back {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  margin-bottom: 12px;
  font-size: 13px;
  color: var(--sub);
  cursor: pointer;

  &:hover {
    color: var(--acc);
  }
}

.state {
  padding: 56px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: var(--sub);
}

.post {
  padding: 26px 30px;
}

.post-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;

  .time {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    color: var(--muted);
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

.author-action {
  font-size: 13px;
  color: var(--muted);
}

.interview-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: -6px 0 18px;

  span {
    font-size: 13px;
    padding: 2px 10px;
    border: 1px solid var(--line);
    border-radius: 4px;
    color: var(--sub);
  }
}

.post-title {
  font-size: 24px;
  font-weight: 600;
  line-height: 1.4;
  margin-bottom: 14px;
  word-break: break-word;
}

.post-author {
  display: flex;
  align-items: center;
  gap: 10px;
  padding-bottom: 18px;
  margin-bottom: 18px;
  border-bottom: 1px solid var(--line);

  .author-avatar {
    width: 32px;
    height: 32px;
    font-size: 14px;
  }

  .author-name {
    font-size: 14px;
    font-weight: 500;
  }
}

.post-content {
  font-size: 15px;
  line-height: 1.9;
  color: var(--text-2);
  white-space: pre-wrap;
  word-break: break-word;
  min-height: 80px;
}

.post-actions {
  display: flex;
  gap: 8px;
  margin-top: 24px;
}

.like-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 14px;
  border: 1px solid var(--line);
  border-radius: 17px;
  background: transparent;
  color: var(--sub);
  font-size: 14px;
  transition: background 0.15s, color 0.15s, border-color 0.15s;

  &:hover {
    border-color: var(--acc);
    color: var(--acc);
  }

  &.liked {
    border-color: var(--acc);
    background: var(--chip);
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

a.like-btn {
  cursor: pointer;
}

.comments {
  margin-top: 14px;
  padding: 22px 30px;
  scroll-margin-top: calc(var(--header-h) + 16px);

  .comments-title {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 16px;

    .count {
      margin-left: 4px;
      font-size: 14px;
      font-weight: 400;
      color: var(--muted);
    }
  }
}

.comment-form {
  display: flex;
  gap: 12px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--line);

  .me-avatar {
    width: 34px;
    height: 34px;
    font-size: 13px;
    background: var(--acc);
    color: #fff;
  }

  .form-body {
    flex: 1;
    min-width: 0;
  }

  textarea {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--page);
    outline: none;
    resize: vertical;
    font-size: 14px;
    line-height: 1.7;
    transition: border-color 0.15s, background 0.15s;

    &::placeholder {
      color: var(--muted);
    }

    &:focus {
      border-color: var(--acc);
      background: #fff;
    }
  }

  .form-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 8px;

    .hint {
      font-size: 12px;
      color: var(--muted);
    }

    .btn {
      height: 32px;
    }
  }
}

.comment-login {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 16px;
  border-radius: 8px;
  background: var(--page);
  font-size: 14px;
  color: var(--sub);

  .btn {
    height: 32px;
  }
}

.comment {
  display: flex;
  gap: 12px;
  padding: 16px 0;

  & + .comment {
    border-top: 1px solid var(--line);
  }

  .c-avatar {
    width: 32px;
    height: 32px;
    font-size: 13px;
  }

  .c-body {
    flex: 1;
    min-width: 0;
  }

  .c-head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 4px;
    font-size: 13px;
  }

  .c-name {
    font-weight: 500;
  }

  .c-tag {
    font-size: 11px;
    line-height: 16px;
    padding: 0 6px;
  }

  .c-time {
    color: var(--muted);
    font-size: 12px;
  }

  .c-del {
    margin-left: auto;
    display: none;
    align-items: center;
    gap: 3px;
    border: none;
    background: transparent;
    font-size: 12px;
    color: var(--muted);

    &:hover {
      color: var(--danger);
    }
  }

  &:hover .c-del {
    display: inline-flex;
  }

  .c-content {
    font-size: 14px;
    line-height: 1.75;
    color: var(--text-2);
    white-space: pre-wrap;
    word-break: break-word;
  }
}

.comment-empty {
  padding: 28px 0 8px;
  text-align: center;
  font-size: 13px;
  color: var(--muted);
}

.side {
  width: 290px;
  flex: none;
  margin-top: 32px;
  position: sticky;
  top: calc(var(--header-h) + 20px);
}

.side-card {
  padding: 16px 18px;
  margin-bottom: 14px;
}

.community-head {
  display: flex;
  align-items: center;
  gap: 12px;

  .c-icon {
    width: 40px;
    height: 40px;
    border-radius: 10px;
    background: var(--chip);
    color: var(--chip-text);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .c-name {
    font-size: 15px;
    font-weight: 600;
  }

  .c-date {
    font-size: 12px;
    color: var(--muted);
  }
}

.c-intro {
  margin-top: 12px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--text-2);
}

.side-text {
  font-size: 13px;
  color: var(--sub);
  margin-bottom: 12px;
}

.full {
  width: 100%;
}

@media (max-width: 900px) {
  .detail {
    flex-direction: column;
    padding: 12px;
  }

  .side {
    position: static;
    width: 100%;
    margin-top: 0;
  }
}
</style>
