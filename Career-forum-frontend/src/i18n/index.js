import Vue from 'vue';
import VueI18n from 'vue-i18n';
import ja from './ja';
import zh from './zh';
import en from './en';

Vue.use(VueI18n);

// 支持的语言，按切换菜单里的顺序排列
export const LOCALES = [
  { code: 'ja', name: '日本語', htmlLang: 'ja' },
  { code: 'zh', name: '中文', htmlLang: 'zh-CN' },
  { code: 'en', name: 'English', htmlLang: 'en' }
];

const STORAGE_KEY = 'locale';
const DEFAULT_LOCALE = 'ja';

function savedLocale() {
  try {
    const l = localStorage.getItem(STORAGE_KEY);
    return LOCALES.some(x => x.code === l) ? l : null;
  } catch (e) {
    return null;
  }
}

const i18n = new VueI18n({
  // 默认日语；用户切换过语言就用他选的，并且下次打开还记得
  locale: savedLocale() || DEFAULT_LOCALE,
  fallbackLocale: 'zh',
  messages: { ja, zh, en },
  silentTranslationWarn: true
});

function applyHtmlLang(code) {
  const l = LOCALES.find(x => x.code === code);
  document.documentElement.lang = l ? l.htmlLang : code;
}
applyHtmlLang(i18n.locale);

// 切换语言：界面文字立刻变化，不用刷新页面
export function setLocale(code) {
  if (!LOCALES.some(x => x.code === code)) return;
  i18n.locale = code;
  applyHtmlLang(code);
  try {
    localStorage.setItem(STORAGE_KEY, code);
  } catch (e) {
    // 浏览器禁止本地存储时，只是下次打开不记得选择
  }
}

// 取语言包里的数组或对象（$t 只适合取字符串）
export function tm(key) {
  const read = locale =>
    key.split('.').reduce((obj, k) => (obj == null ? undefined : obj[k]), i18n.getLocaleMessage(locale));
  const v = read(i18n.locale);
  return v === undefined ? read(i18n.fallbackLocale) : v;
}

// “3 分钟前”这样的相对时间，超过一周显示日期
export function relativeTime(t) {
  if (!t) return '';
  const date = new Date(t);
  if (isNaN(date.getTime())) return '';
  const diff = (Date.now() - date.getTime()) / 1000;
  if (diff < 60) return i18n.t('time.justNow');
  if (diff < 3600) return i18n.t('time.minutesAgo', { n: Math.floor(diff / 60) });
  if (diff < 86400) return i18n.t('time.hoursAgo', { n: Math.floor(diff / 3600) });
  if (diff < 86400 * 2) return i18n.t('time.yesterday');
  if (diff < 86400 * 7) return i18n.t('time.daysAgo', { n: Math.floor(diff / 86400) });
  return formatDate(date);
}

export function formatDate(t) {
  const d = new Date(t);
  if (isNaN(d.getTime())) return '';
  const pad = n => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function formatDateTime(t) {
  const d = new Date(t);
  if (isNaN(d.getTime())) return '';
  const pad = n => String(n).padStart(2, '0');
  return `${formatDate(d)} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

// 把后端返回的错误码翻译成当前语言的提示；后端返回的中文文字不直接显示
export function errorText(res, fallbackKey = 'errors.unknown') {
  const code = res && res.code;
  if (code && i18n.te(`errors.${code}`)) return i18n.t(`errors.${code}`);
  return i18n.t(fallbackKey);
}

export default i18n;
