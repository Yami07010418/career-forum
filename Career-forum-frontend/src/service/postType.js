/*
 * 帖子类型（纯前端版本）
 * 后端还没有“帖子类型”字段，所以用标题前缀来区分：
 *   标题以【提问】开头 → 提问帖
 *   其他所有帖子     → 分享帖（包括旧帖子）
 * 以后后端加了 post_type 字段，只需要改 getPostType，页面代码不用动。
 */

export const QUESTION_PREFIX = '【提问】';

export const TYPES = {
  question: { key: 'question', label: '提问' },
  share: { key: 'share', label: '分享' }
};

export function getPostType(post) {
  const title = (post && post.title) || '';
  return title.startsWith(QUESTION_PREFIX) ? 'question' : 'share';
}

export function isQuestion(post) {
  return getPostType(post) === 'question';
}

// 去掉类型前缀后的标题，用于展示
export function displayTitle(post) {
  const title = (post && post.title) || '';
  return title.startsWith(QUESTION_PREFIX) ? title.slice(QUESTION_PREFIX.length).trim() : title;
}

// 发布时根据类型拼出最终标题
export function buildTitle(type, title) {
  let t = (title || '').trim();
  if (t.startsWith(QUESTION_PREFIX)) t = t.slice(QUESTION_PREFIX.length).trim();
  return type === 'question' ? QUESTION_PREFIX + t : t;
}

// 社区名里带“面试”的，分享帖按面经处理
export function isInterviewCommunity(name) {
  return /面试|面经/.test(name || '');
}

/* ---------- 发帖模板 ---------- */

export const QUESTION_TEMPLATE = '【我的背景】\n\n【遇到的问题】\n\n【想得到什么建议】\n';

export const INTERVIEW_TEMPLATE = '公司：\n岗位：\n轮次：\n结果：\n\n【面试过程】\n\n【问到的问题】\n\n【感想和建议】\n';

const INTERVIEW_FIELDS = ['公司', '岗位', '轮次', '结果'];

// 从面经正文里解析出“公司：xxx”这样的字段，用于在列表里显示小标签
export function parseInterviewInfo(content) {
  const info = [];
  const text = content || '';
  INTERVIEW_FIELDS.forEach(field => {
    const m = text.match(new RegExp('^\\s*' + field + '[:：]\\s*(.+)$', 'm'));
    if (m && m[1].trim()) info.push({ field, value: m[1].trim() });
  });
  return info;
}

// 列表摘要里去掉面经字段行和模板标题，让摘要更像正文
export function excerptText(content) {
  return (content || '')
    .split('\n')
    .filter(line => !new RegExp('^\\s*(' + INTERVIEW_FIELDS.join('|') + ')[:：]').test(line))
    .map(line => line.replace(/^【[^】]*】\s*/, ''))
    .filter(line => line.trim())
    .join('\n');
}
