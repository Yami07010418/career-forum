<template>
  <div class="detail">
    <main class="main">
      <a class="back" @click="goBack"><Icon name="chevron-left" :size="16" />返回</a>

      <div v-if="loading" class="card state">加载中…</div>

      <div v-else-if="errorMsg" class="card state">
        <Icon name="inbox" :size="28" />
        <p>{{ errorMsg }}</p>
        <button v-if="needLogin" class="btn btn-primary" @click="goLogin">去登录</button>
      </div>

      <article v-else class="card post">
        <div class="post-meta">
          <span class="type-tag" :class="isQuestion ? 'tag-question' : 'tag-share'">{{ isQuestion ? "提问" : "分享" }}</span>
          <span v-if="communityName" class="chip">{{ communityName }}</span>
          <span class="time"><Icon name="clock" :size="13" />{{ formatTime(post.create_time) }}</span>
        </div>

        <h1 class="post-title">{{ title }}</h1>

        <div class="post-author">
          <span class="avatar author-avatar">{{ (post.author_name || "匿").slice(0, 1) }}</span>
          <span class="author-name">{{ post.author_name || "匿名用户" }}</span>
          <span v-if="isQuestion" class="author-action">提问</span>
        </div>

        <div v-if="interviewInfo.length" class="interview-tags">
          <span v-for="f in interviewInfo" :key="f.field">{{ f.field }}：{{ f.value }}</span>
        </div>

        <div class="post-content">{{ post.content }}</div>

        <div class="post-actions">
          <button
            class="like-btn"
            :class="{ liked: liked }"
            :aria-label="liked ? '取消点赞' : '点赞'"
            @click="vote"
          >
            <Icon name="thumb-up" :size="17" />
            <span>{{ Math.max(post.vote_num || 0, 0) }}</span>
          </button>
          <button
            class="like-btn"
            :class="{ liked: favorited }"
            :aria-label="favorited ? '取消收藏' : '收藏'"
            @click="toggleFav"
          >
            <Icon name="bookmark" :size="17" />
            <span>{{ favorited ? "已收藏" : "收藏" }}</span>
          </button>
          <a class="like-btn" href="#comments">
            <Icon name="message" :size="17" />
            <span>{{ comments.length ? comments.length + (isQuestion ? " 个回答" : " 条评论") : (isQuestion ? "写回答" : "评论") }}</span>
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
              :placeholder="isQuestion ? '分享你的经验或建议，帮提问的人解决问题' : '写下你的看法或经验，友善交流'"
              @keydown.ctrl.enter="submitComment"
            ></textarea>
            <div class="form-foot">
              <span class="hint">{{ newComment.length }}/{{ commentMax }} · Ctrl + Enter 发送</span>
              <button class="btn btn-primary" :disabled="!newComment.trim()" @click="submitComment">发表{{ word }}</button>
            </div>
            <div v-if="commentError" class="form-error">{{ commentError }}</div>
          </div>
        </div>
        <div v-else class="comment-login">
          <span>登录后{{ isQuestion ? "写回答" : "参与评论" }}</span>
          <button class="btn btn-primary" @click="goLogin">去登录</button>
        </div>

        <ul v-if="comments.length" class="comment-list">
          <li v-for="c in comments" :key="c.id" class="comment">
            <span class="avatar c-avatar">{{ (c.author_name || "匿").slice(0, 1).toUpperCase() }}</span>
            <div class="c-body">
              <div class="c-head">
                <span class="c-name">{{ c.author_name }}</span>
                <span v-if="c.author_name === post.author_name" class="chip c-tag">作者</span>
                <span class="c-time">{{ relativeTime(c.create_time) }}</span>
                <button v-if="c.author_id === myId" class="c-del" :aria-label="'删除' + word" @click="removeComment(c)">
                  <Icon name="trash" :size="14" />删除
                </button>
              </div>
              <p class="c-content">{{ c.content }}</p>
            </div>
          </li>
        </ul>
        <p v-else class="comment-empty">{{ isQuestion ? "还没有人回答，来做第一个吧" : "还没有评论，来说第一句吧" }}</p>
      </section>
    </main>

    <aside class="side">
      <div v-if="post.community_detail" class="card side-card">
        <div class="community-head">
          <span class="c-icon"><Icon :name="communityIconName" :size="18" /></span>
          <div>
            <div class="c-name">{{ communityName }}</div>
            <div v-if="post.community_detail.create_time" class="c-date">
              创建于 {{ formatDate(post.community_detail.create_time) }}
            </div>
          </div>
        </div>
        <p v-if="post.community_detail.introduction" class="c-intro">
          {{ post.community_detail.introduction }}
        </p>
      </div>

      <div class="card side-card">
        <p class="side-text">有类似的问题，或者想分享你的经历？</p>
        <button class="btn btn-primary full" @click="goPublish"><Icon name="pencil" :size="14" />发布帖子</button>
      </div>
    </aside>
  </div>
</template>

<script>
import { toggleLike, isLiked } from "@/service/likes";
import { toggleFavorite, isFavorite } from "@/service/favorites";
import { getComments, addComment, deleteComment } from "@/service/comments";
import { communityLabel, communityIcon } from "@/service/communities";
import { getPostType, displayTitle, isInterviewCommunity, parseInterviewInfo } from "@/service/postType";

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
      return name ? name.slice(0, 1).toUpperCase() : "我";
    },
    isQuestion() {
      return getPostType(this.post) === "question";
    },
    word() {
      return this.isQuestion ? "回答" : "评论";
    },
    title() {
      return displayTitle(this.post);
    },
    interviewInfo() {
      if (this.isQuestion || !isInterviewCommunity(this.communityName)) return [];
      return parseInterviewInfo(this.post.content);
    },
    communityIconName() {
      return communityIcon(this.post.community_detail);
    },
    communityName() {
      return this.post.community_detail ? communityLabel(this.post.community_detail) : "";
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
            this.liked = isLiked(response.data.id);
            this.favorited = isFavorite(response.data.id);
            this.loadComments();
          } else {
            this.needLogin = response.code === 1006 || response.code === 1007;
            this.errorMsg = this.needLogin ? "登录后才能查看帖子" : response.msg || "帖子不存在或已被删除";
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = "加载失败，请检查后端是否启动";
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
    loadComments() {
      getComments(this.post.id).then(list => {
        this.comments = list;
        // 从首页点“评论”进来时，数据加载完再滚动到评论区
        if (this.$route.hash === "#comments") {
          this.$nextTick(() => {
            const el = document.getElementById("comments");
            if (el) el.scrollIntoView({ behavior: "smooth" });
          });
        }
      });
    },
    submitComment() {
      if (!this.newComment.trim()) return;
      addComment(this.post.id, this.newComment)
        .then(comment => {
          this.comments.unshift(comment);
          this.newComment = "";
          this.commentError = "";
        })
        .catch(err => {
          this.commentError = err.message || "评论失败";
        });
    },
    removeComment(c) {
      if (!window.confirm("确定删除这条" + this.word + "吗？")) return;
      deleteComment(this.post.id, c.id)
        .then(() => {
          this.comments = this.comments.filter(x => x.id !== c.id);
        })
        .catch(err => alert(err.message || "删除失败"));
    },
    relativeTime(ts) {
      const diff = (Date.now() - ts) / 1000;
      if (diff < 60) return "刚刚";
      if (diff < 3600) return Math.floor(diff / 60) + " 分钟前";
      if (diff < 86400) return Math.floor(diff / 3600) + " 小时前";
      if (diff < 86400 * 7) return Math.floor(diff / 86400) + " 天前";
      return this.formatDate(ts);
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
      if (!t) return "";
      const date = new Date(t);
      if (isNaN(date.getTime())) return "";
      const pad = n => String(n).padStart(2, "0");
      return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
    },
    formatDate(t) {
      return this.formatTime(t).slice(0, 10);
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
