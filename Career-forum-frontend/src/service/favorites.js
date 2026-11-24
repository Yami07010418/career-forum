import store from '../store';
import { communityLabel } from './communities';

/*
 * 收藏功能（纯前端版本）
 * 后端还没有收藏接口，所以先存在浏览器 localStorage 里，按用户区分。
 * 以后后端加了接口，只需要把这里的函数改成调用接口，页面代码不用动。
 */

function storageKey() {
  return 'favorites_' + (store.getters.userID || 'guest');
}

export function readFavorites() {
  try {
    return JSON.parse(localStorage.getItem(storageKey())) || {};
  } catch (e) {
    return {};
  }
}

function writeFavorites(map) {
  try {
    localStorage.setItem(storageKey(), JSON.stringify(map));
  } catch (e) {
    // 存储不可用时忽略
  }
}

export function isFavorite(postId) {
  return !!readFavorites()[String(postId)];
}

// 收藏列表，最近收藏的在前
export function listFavorites() {
  return Object.values(readFavorites()).sort((a, b) => b.saved_at - a.saved_at);
}

// 切换收藏，返回切换后的状态（true = 已收藏）
export function toggleFavorite(post) {
  const id = String(post.id);
  const map = readFavorites();
  if (map[id]) {
    delete map[id];
    writeFavorites(map);
    return false;
  }
  // 保存一份帖子快照，收藏页不用再逐条请求后端
  map[id] = {
    id,
    title: post.title,
    content: post.content,
    author_name: post.author_name,
    community_id: post.community_detail ? post.community_detail.community_id : undefined,
    community_name: communityLabel(post.community_detail || { community_name: post.community_name }),
    create_time: post.create_time,
    saved_at: Date.now()
  };
  writeFavorites(map);
  return true;
}

export function removeFavorite(postId) {
  const map = readFavorites();
  delete map[String(postId)];
  writeFavorites(map);
}
