<template>
  <div class="publish">
    <main class="card editor">
      <div class="editor-head">
        <h2>{{ $t("publish.heading") }}</h2>
        <p>{{ $t("publish.sub") }}</p>
      </div>

      <div class="field">
        <span class="label">{{ $t("publish.type") }}</span>
        <div class="type-cards">
          <div class="type-card t-question" :class="{ active: type === 'question' }" @click="setType('question')">
            <div class="t-name"><Icon name="help" :size="16" />{{ $t("type.question") }}</div>
            <div class="t-desc">{{ $t("publish.questionDesc") }}</div>
          </div>
          <div class="type-card t-share" :class="{ active: type === 'share' }" @click="setType('share')">
            <div class="t-name"><Icon name="pencil" :size="16" />{{ $t("type.share") }}</div>
            <div class="t-desc">{{ $t("publish.shareDesc") }}</div>
          </div>
        </div>
      </div>

      <div class="field">
        <span class="label">{{ $t("publish.community") }}</span>
        <div class="community-options">
          <span
            v-for="community in communityList"
            :key="community.community_id"
            class="option"
            :class="{ active: selectCommunity.community_id === community.community_id }"
            @click="setCommunity(community)"
          >
            <Icon :name="community.icon" :size="13" />{{ communityLabel(community) }}
          </span>
          <span v-if="communityList.length === 0" class="hint">{{ $t("publish.communityLoading") }}</span>
        </div>
      </div>

      <div class="field">
        <span class="label">{{ isQuestion ? $t("publish.questionLabel") : $t("publish.titleLabel") }}</span>
        <div class="input-wrap">
          <input
            v-model="title"
            type="text"
            :maxlength="titleLimit"
            :placeholder="isQuestion ? $t('publish.questionPlaceholder') : $t('publish.titlePlaceholder')"
          />
          <span class="counter">{{ title.length }}/{{ titleLimit }}</span>
        </div>
      </div>

      <div class="field">
        <span class="label">{{ isQuestion ? $t("publish.detailLabel") : $t("publish.bodyLabel") }}</span>
        <div class="input-wrap">
          <textarea
            v-model="content"
            :maxlength="contentMax"
            rows="12"
            :placeholder="isQuestion ? $t('publish.detailPlaceholder') : $t('publish.bodyPlaceholder')"
          ></textarea>
          <span class="counter textarea-counter">{{ content.length }}/{{ contentMax }}</span>
        </div>
        <p v-if="isInterview" class="field-tip">
          {{ $t("publish.interviewTip") }}
        </p>
      </div>

      <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>

      <div class="editor-foot">
        <button class="btn" @click="cancel">{{ $t("common.cancel") }}</button>
        <button class="btn btn-primary" :disabled="submitting" @click="submit">
          <Icon :name="isQuestion ? 'help' : 'pencil'" :size="14" />
          {{ submitting ? $t("publish.publishing") : isQuestion ? $t("publish.publishQuestion") : $t("publish.publishShare") }}
        </button>
      </div>
    </main>

    <aside class="side">
      <div class="card tips">
        <h3><Icon name="file-text" :size="16" />{{ isQuestion ? $t("publish.tipsQuestionTitle") : $t("publish.tipsShareTitle") }}</h3>
        <ul>
          <li v-for="(tip, i) in tips" :key="i"><b>{{ tip.title }}</b>{{ tip.text }}</li>
        </ul>
      </div>
    </aside>
  </div>
</template>

<script>
import { buildTitle, QUESTION_PREFIX, questionTemplate, interviewTemplate } from "@/service/postType";
import { normalizeCommunities, communityLabel, isInterviewCommunity } from "@/service/communities";
import { tm, errorText } from "@/i18n";

export default {
  name: "Publish",
  data() {
    return {
      type: this.$route.query.type === "question" ? "question" : "share",
      title: "",
      content: "",
      lastTemplate: "",
      titleMax: 100,
      contentMax: 5000,
      selectCommunity: {},
      communityList: [],
      errorMsg: "",
      submitting: false
    };
  },
  computed: {
    isQuestion() {
      return this.type === "question";
    },
    isInterview() {
      return !this.isQuestion && isInterviewCommunity(this.selectCommunity);
    },
    // 提问帖要给【提问】前缀留出长度
    titleLimit() {
      return this.isQuestion ? this.titleMax - QUESTION_PREFIX.length : this.titleMax;
    },
    currentTemplate() {
      if (this.isQuestion) return questionTemplate();
      if (this.isInterview) return interviewTemplate();
      return "";
    },
    tips() {
      return tm(this.isQuestion ? "publish.tipsQuestion" : "publish.tipsShare") || [];
    }
  },
  watch: {
    title() {
      this.errorMsg = "";
    },
    content() {
      this.errorMsg = "";
    },
    selectCommunity() {
      this.errorMsg = "";
    },
    // 切换语言时，如果正文还是没改过的模板，就换成新语言的模板
    "$i18n.locale"() {
      this.applyTemplate();
    }
  },
  methods: {
    communityLabel(community) {
      return communityLabel(community);
    },
    setType(type) {
      this.type = type;
      this.applyTemplate();
    },
    setCommunity(community) {
      this.selectCommunity = community;
      this.applyTemplate();
    },
    // 正文为空或还是上一个模板时，换成当前类型对应的模板；用户写过的内容不覆盖
    applyTemplate() {
      const untouched = !this.content.trim() || this.content === this.lastTemplate;
      if (untouched) {
        this.content = this.currentTemplate;
        this.lastTemplate = this.currentTemplate;
      }
    },
    submit() {
      if (!this.selectCommunity.community_id) {
        this.errorMsg = this.$t("publish.errChooseCommunity");
        return;
      }
      if (!this.title.trim()) {
        this.errorMsg = this.isQuestion ? this.$t("publish.errFillQuestion") : this.$t("publish.errFillTitle");
        return;
      }
      const content = this.content.trim();
      if (!content || content === this.currentTemplate.trim()) {
        this.errorMsg = this.isQuestion ? this.$t("publish.errFillDetail") : this.$t("publish.errFillBody");
        return;
      }
      this.submitting = true;
      this.$axios({
        method: "post",
        url: "/post",
        data: JSON.stringify({
          title: buildTitle(this.type, this.title),
          content,
          community_id: this.selectCommunity.community_id
        })
      })
        .then(response => {
          if (response.code === 1000) {
            this.$router.push({ path: "/" });
          } else {
            this.errorMsg = errorText(response, "publish.errFailed");
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = this.$t("publish.errRequest");
        })
        .finally(() => {
          this.submitting = false;
        });
    },
    cancel() {
      if (window.history.length > 1) {
        this.$router.back();
      } else {
        this.$router.push({ path: "/" });
      }
    },
    getCommunityList() {
      this.$axios({ method: "get", url: "/community" })
        .then(response => {
          if (response.code === 1000) {
            this.communityList = normalizeCommunities(response.data);
          }
        })
        .catch(error => console.log(error));
    }
  },
  mounted() {
    this.getCommunityList();
    this.applyTemplate();
  }
};
</script>

<style lang="less" scoped>
.publish {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.editor {
  flex: 1;
  min-width: 0;
  padding: 24px 28px;
}

.editor-head {
  margin-bottom: 22px;

  h2 {
    font-size: 20px;
    font-weight: 600;
    margin-bottom: 4px;
  }

  p {
    font-size: 13px;
    color: var(--sub);
  }
}

.field {
  margin-bottom: 20px;

  .label {
    display: block;
    font-size: 14px;
    font-weight: 500;
    margin-bottom: 8px;
  }
}

.community-options {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;

  .option {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 6px 14px;
    border-radius: 16px;
    border: 1px solid var(--line);
    background: var(--card);
    font-size: 13px;
    color: var(--sub);
    cursor: pointer;
    transition: all 0.15s;

    &:hover {
      color: var(--acc);
      border-color: var(--acc);
    }

    &.active {
      background: var(--acc);
      border-color: var(--acc);
      color: #fff;
    }
  }

  .hint {
    font-size: 13px;
    color: var(--muted);
  }
}

.input-wrap {
  position: relative;

  input,
  textarea {
    width: 100%;
    border: 1px solid var(--line);
    border-radius: 8px;
    background: var(--page);
    outline: none;
    font-size: 14px;
    transition: border-color 0.15s, background 0.15s;

    &::placeholder {
      color: var(--muted);
    }

    &:focus {
      border-color: var(--acc);
      background: #fff;
    }
  }

  input {
    height: 44px;
    padding: 0 70px 0 14px;
    font-size: 15px;
  }

  textarea {
    display: block;
    padding: 12px 14px 28px;
    line-height: 1.75;
    resize: vertical;
    min-height: 240px;
  }

  .counter {
    position: absolute;
    right: 12px;
    top: 50%;
    transform: translateY(-50%);
    font-size: 12px;
    color: var(--muted);
  }

  .textarea-counter {
    top: auto;
    bottom: 8px;
    transform: none;
  }
}

.editor-foot {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
}

.side {
  width: 290px;
  flex: none;
  position: sticky;
  top: calc(var(--header-h) + 20px);
}

.tips {
  padding: 18px;

  h3 {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 15px;
    font-weight: 600;
    margin-bottom: 12px;

    .icon {
      color: var(--acc);
    }
  }

  li {
    font-size: 13px;
    line-height: 1.7;
    color: var(--text-2);
    padding: 8px 0;

    & + li {
      border-top: 1px solid var(--line);
    }

    b {
      display: block;
      color: var(--text);
      font-weight: 600;
    }
  }
}

.type-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;

  .type-card {
    padding: 12px 16px;
    border: 1px solid var(--line);
    border-radius: var(--radius);
    cursor: pointer;
    transition: all 0.15s;

    .t-name {
      display: flex;
      align-items: center;
      gap: 6px;
      font-size: 15px;
      font-weight: 600;
      color: var(--sub);
    }

    .t-desc {
      margin-top: 2px;
      font-size: 12px;
      color: var(--muted);
    }

    &:hover {
      border-color: var(--border-hover, #c9d3e6);
    }

    &.t-question.active {
      border-color: var(--q-text);
      background: var(--q-bg);

      .t-name,
      .t-desc {
        color: var(--q-text);
      }
    }

    &.t-share.active {
      border-color: var(--s-text);
      background: var(--s-bg);

      .t-name,
      .t-desc {
        color: var(--s-text);
      }
    }
  }
}

.field-tip {
  margin-top: 6px;
  font-size: 12px;
  color: var(--muted);
}

@media (max-width: 900px) {
  .publish {
    flex-direction: column;
    padding: 12px;
  }

  .side {
    position: static;
    width: 100%;
  }
}
</style>
