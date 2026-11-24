<template>
  <div class="publish">
    <main class="card editor">
      <div class="editor-head">
        <h2>发布帖子</h2>
        <p>提一个求职问题，或者分享你的经验和面经</p>
      </div>

      <div class="field">
        <span class="label">类型</span>
        <div class="type-cards">
          <div class="type-card t-question" :class="{ active: type === 'question' }" @click="setType('question')">
            <div class="t-name"><Icon name="help" :size="16" />提问</div>
            <div class="t-desc">有问题，想听大家的建议</div>
          </div>
          <div class="type-card t-share" :class="{ active: type === 'share' }" @click="setType('share')">
            <div class="t-name"><Icon name="pencil" :size="16" />分享</div>
            <div class="t-desc">经验、面经、心得和资料</div>
          </div>
        </div>
      </div>

      <div class="field">
        <span class="label">社区</span>
        <div class="community-options">
          <span
            v-for="community in communityList"
            :key="community.community_id"
            class="option"
            :class="{ active: selectCommunity.community_id === community.community_id }"
            @click="setCommunity(community)"
          >
            <Icon :name="community.icon" :size="13" />{{ community.community_name }}
          </span>
          <span v-if="communityList.length === 0" class="hint">社区列表加载中或加载失败</span>
        </div>
      </div>

      <div class="field">
        <span class="label">{{ isQuestion ? "问题" : "标题" }}</span>
        <div class="input-wrap">
          <input
            v-model="title"
            type="text"
            :maxlength="titleLimit"
            :placeholder="isQuestion ? '用一句话说清楚你的问题，比如：N2 刚过，日语面试会不会跟不上？' : '给你的经验起个标题，比如：乐天 IT 岗二面面经'"
          />
          <span class="counter">{{ title.length }}/{{ titleLimit }}</span>
        </div>
      </div>

      <div class="field">
        <span class="label">{{ isQuestion ? "补充说明" : "正文" }}</span>
        <div class="input-wrap">
          <textarea
            v-model="content"
            :maxlength="contentMax"
            rows="12"
            :placeholder="isQuestion ? '补充你的背景和具体情况' : '写下你的经验、过程和建议'"
          ></textarea>
          <span class="counter textarea-counter">{{ content.length }}/{{ contentMax }}</span>
        </div>
        <p v-if="isInterview" class="field-tip">
          按模板填写公司、岗位、轮次和结果，首页会把它们显示成小标签。
        </p>
      </div>

      <div v-if="errorMsg" class="form-error">{{ errorMsg }}</div>

      <div class="editor-foot">
        <button class="btn" @click="cancel">取消</button>
        <button class="btn btn-primary" :disabled="submitting" @click="submit">
          <Icon :name="isQuestion ? 'help' : 'pencil'" :size="14" />
          {{ submitting ? "发布中…" : isQuestion ? "发布问题" : "发布分享" }}
        </button>
      </div>
    </main>

    <aside class="side">
      <div class="card tips">
        <h3><Icon name="file-text" :size="16" />{{ isQuestion ? "怎样提问更容易得到回答" : "分享小建议" }}</h3>
        <ul v-if="isQuestion">
          <li><b>标题就是问题</b>：一句话说清楚你想知道什么，最好以问号结尾。</li>
          <li><b>说明背景</b>：年级、专业方向、日语水平、目标公司类型。</li>
          <li><b>具体一点</b>：写清楚你已经试过什么、卡在哪里。</li>
          <li><b>友善交流</b>：对事不对人，记得感谢回答你的人。</li>
        </ul>
        <ul v-else>
          <li><b>面经</b>：发到“面试”相关社区，按模板写公司、岗位、轮次和结果。</li>
          <li><b>写过程</b>：时间线、准备方法、踩过的坑，比结论更有用。</li>
          <li><b>尊重隐私</b>：不要公开面试官或他人的姓名、联系方式。</li>
          <li><b>友善交流</b>：禁止人身攻击和广告。</li>
        </ul>
      </div>
    </aside>
  </div>
</template>

<script>
import {
  buildTitle,
  isInterviewCommunity,
  QUESTION_PREFIX,
  QUESTION_TEMPLATE,
  INTERVIEW_TEMPLATE
} from "@/service/postType";
import { normalizeCommunities } from "@/service/communities";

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
      return !this.isQuestion && isInterviewCommunity(this.selectCommunity.community_name);
    },
    // 提问帖要给【提问】前缀留出长度
    titleLimit() {
      return this.isQuestion ? this.titleMax - QUESTION_PREFIX.length : this.titleMax;
    },
    currentTemplate() {
      if (this.isQuestion) return QUESTION_TEMPLATE;
      if (this.isInterview) return INTERVIEW_TEMPLATE;
      return "";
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
    }
  },
  methods: {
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
        this.errorMsg = "请先选择一个社区";
        return;
      }
      if (!this.title.trim()) {
        this.errorMsg = this.isQuestion ? "请填写你的问题" : "请填写标题";
        return;
      }
      const content = this.content.trim();
      if (!content || content === this.currentTemplate.trim()) {
        this.errorMsg = this.isQuestion ? "请补充一下具体情况" : "请填写正文";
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
            this.errorMsg = typeof response.msg === "string" ? response.msg : "发布失败";
          }
        })
        .catch(error => {
          console.log(error);
          this.errorMsg = "发布请求失败，请检查后端是否启动";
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
