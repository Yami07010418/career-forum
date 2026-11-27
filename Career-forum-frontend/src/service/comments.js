import store from '../store';
import i18n from '../i18n';

/*
 * 评论功能（纯前端版本）
 * 后端还没有评论接口，所以评论先存在浏览器 localStorage 里：
 * 只有在同一个浏览器里才能看到，别人看不到你的评论。
 * 函数都返回 Promise，和以后调用后端接口的写法一致，
 * 等后端加好接口，只需要把这里改成 axios 请求，页面代码不用动。
 */

const KEY = 'comments_v1';

function readAll() {
  try {
    return JSON.parse(localStorage.getItem(KEY)) || {};
  } catch (e) {
    return {};
  }
}

function writeAll(all) {
  try {
    localStorage.setItem(KEY, JSON.stringify(all));
  } catch (e) {
    // 存储不可用时忽略
  }
}

// 某个帖子的评论数（同步，列表页用）
export function countComments(postId) {
  return (readAll()[String(postId)] || []).length;
}

// 最早的一条评论（同步，提问帖在列表里展示“第一条回答”用）
export function firstComment(postId) {
  const list = readAll()[String(postId)] || [];
  if (!list.length) return null;
  return list.reduce((a, b) => (a.create_time <= b.create_time ? a : b));
}

// 获取评论列表，最新的在前
export function getComments(postId) {
  const list = (readAll()[String(postId)] || []).slice();
  list.sort((a, b) => b.create_time - a.create_time);
  return Promise.resolve(list);
}

export function addComment(postId, content) {
  const text = (content || '').trim();
  if (!text) return Promise.reject(new Error(i18n.t('post.commentEmpty')));
  if (!store.getters.isLogin) return Promise.reject(new Error(i18n.t('post.loginFirst')));

  const all = readAll();
  const id = String(postId);
  const comment = {
    id: Date.now().toString(36) + Math.random().toString(36).slice(2, 6),
    post_id: id,
    author_id: String(store.getters.userID),
    author_name: store.getters.username || i18n.t('common.anonymous'),
    content: text,
    create_time: Date.now()
  };
  all[id] = (all[id] || []).concat(comment);
  writeAll(all);
  return Promise.resolve(comment);
}

// 只能删除自己的评论
export function deleteComment(postId, commentId) {
  const all = readAll();
  const id = String(postId);
  const me = String(store.getters.userID);
  const before = all[id] || [];
  const target = before.find(c => c.id === commentId);
  if (!target) return Promise.resolve();
  if (target.author_id !== me) return Promise.reject(new Error(i18n.t('post.deleteOwnOnly')));
  all[id] = before.filter(c => c.id !== commentId);
  writeAll(all);
  return Promise.resolve();
}
