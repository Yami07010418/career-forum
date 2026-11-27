import i18n from '../i18n';

/*
 * 帖子类型（纯前端版本）
 * 后端还没有“帖子类型”字段，所以用标题前缀来区分：
 *   标题以【提问】开头 → 提问帖
 *   其他所有帖子     → 分享帖（包括旧帖子）
 * 前缀只是数据里的内部标记，不管界面是什么语言，存的都是【提问】，显示时会去掉。
 * 以后后端加了 post_type 字段，只需要改 getPostType，页面代码不用动。
 */

export const QUESTION_PREFIX = '【提问】';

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

/* ---------- 发帖模板（跟随当前语言） ---------- */

export function questionTemplate() {
  return i18n.t('templates.question');
}

export function interviewTemplate() {
  return i18n.t('templates.interview');
}

// 面经的字段名：三种语言的模板写法都能识别（帖子用什么语言写的都能显示成小标签）
const INTERVIEW_FIELDS = {
  company: ['公司', '会社', 'Company'],
  position: ['岗位', '職種', 'Position'],
  round: ['轮次', '選考段階', 'Round'],
  result: ['结果', '結果', 'Result']
};

const ALL_LABELS = Object.values(INTERVIEW_FIELDS).reduce((a, b) => a.concat(b), []);
const FIELD_LINE = new RegExp('^\\s*(' + ALL_LABELS.join('|') + ')\\s*[:：]', 'i');

// 从面经正文里解析出“公司：xxx”这样的字段，用于显示小标签。
// 返回 { key, value }，页面用 $t('interview.' + key) 显示当前语言的字段名
export function parseInterviewInfo(content) {
  const info = [];
  const text = content || '';
  Object.keys(INTERVIEW_FIELDS).forEach(key => {
    const labels = INTERVIEW_FIELDS[key].join('|');
    const m = text.match(new RegExp('^\\s*(?:' + labels + ')\\s*[:：]\\s*(.+)$', 'mi'));
    if (m && m[1].trim()) info.push({ key, value: m[1].trim() });
  });
  return info;
}

// 列表摘要里去掉面经字段行和模板标题，让摘要更像正文
export function excerptText(content) {
  return (content || '')
    .split('\n')
    .filter(line => !FIELD_LINE.test(line))
    .map(line => line.replace(/^【[^】]*】\s*/, ''))
    .filter(line => line.trim())
    .join('\n');
}
