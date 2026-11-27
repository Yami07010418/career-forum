<template>
  <div class="favorites">
    <div class="head">
      <h2><Icon name="bookmark" :size="20" />{{ $t("favorites.heading") }}</h2>
      <span class="count">{{ $t("favorites.count", { n: list.length }) }}</span>
    </div>

    <div class="card list">
      <article v-for="item in list" :key="item.id" class="item">
        <div class="item-meta">
          <span v-if="item.community_name" class="chip">{{ labelOf(item) }}</span>
          <span class="time">{{ $t("favorites.savedAt", { date: formatDate(item.saved_at) }) }}</span>
        </div>
        <h3 class="item-title" @click="goDetail(item.id)">{{ titleOf(item) }}</h3>
        <p class="item-excerpt" @click="goDetail(item.id)">{{ item.content }}</p>
        <div class="item-foot">
          <span class="author">
            <span class="avatar author-avatar">{{ (item.author_name || $t("common.anonymous")).slice(0, 1) }}</span>
            {{ item.author_name || $t("common.anonymous") }}
          </span>
          <button class="remove" @click="remove(item)"><Icon name="x" :size="14" />{{ $t("favorites.remove") }}</button>
        </div>
      </article>

      <div v-if="list.length === 0" class="empty">
        <Icon name="bookmark" :size="30" />
        <p>{{ $t("favorites.empty") }}</p>
        <span>{{ $t("favorites.emptyHint") }}</span>
        <button class="btn btn-primary" @click="$router.push('/')">{{ $t("favorites.browse") }}</button>
      </div>
    </div>

    <p class="note">{{ $t("favorites.note") }}</p>
  </div>
</template>

<script>
import { listFavorites, removeFavorite } from "@/service/favorites";
import { displayTitle } from "@/service/postType";
import { communityLabel } from "@/service/communities";

export default {
  name: "Favorites",
  data() {
    return {
      list: []
    };
  },
  methods: {
    load() {
      this.list = listFavorites();
    },
    remove(item) {
      removeFavorite(item.id);
      this.load();
    },
    labelOf(item) {
      return communityLabel(item);
    },
    titleOf(item) {
      return displayTitle(item);
    },
    goDetail(id) {
      this.$router.push({ name: "Content", params: { id } });
    },
    formatDate(ts) {
      const d = new Date(ts);
      const pad = n => String(n).padStart(2, "0");
      return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
    }
  },
  mounted() {
    this.load();
  }
};
</script>

<style lang="less" scoped>
.favorites {
  max-width: 860px;
  margin: 0 auto;
  padding: 24px 20px;
}

.head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 14px;

  h2 {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 20px;
    font-weight: 600;

    .icon {
      color: var(--acc);
    }
  }

  .count {
    font-size: 13px;
    color: var(--muted);
  }
}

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
    margin-bottom: 6px;
    cursor: pointer;

    &:hover {
      color: var(--acc);
    }
  }

  .item-excerpt {
    font-size: 14px;
    line-height: 1.7;
    color: var(--text-2);
    cursor: pointer;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .item-foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 12px;
  }

  .author {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--sub);

    .author-avatar {
      width: 22px;
      height: 22px;
      font-size: 11px;
    }
  }

  .remove {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 4px 8px;
    border: none;
    border-radius: 6px;
    background: transparent;
    font-size: 13px;
    color: var(--muted);

    &:hover {
      background: var(--danger-bg);
      color: var(--danger);
    }
  }
}

.empty {
  padding: 56px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: var(--muted);

  p {
    font-size: 15px;
    color: var(--text);
  }

  span {
    font-size: 13px;
    margin-bottom: 8px;
  }
}

.note {
  margin-top: 12px;
  text-align: center;
  font-size: 12px;
  color: var(--muted);
}
</style>
