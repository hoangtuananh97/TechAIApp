// The news of a person who follows some websites, and how the Go side answers about them.
const ago = (minutes) => new Date(Date.now() - minutes * 60_000).toISOString();
const site = (id, name, more) => ({ id, name, address: `https://${name}/`, host: name, subdomains: false, tech: false, by_links: false, unseen: 0, error: '', moved: '', reason_vi: '', ...more });
const NO_GRADE = { level: '', score: 0, words: '', by_ai: false };
const grade = (level, more) => ({ ...NO_GRADE, level, ...more });
const item = (id, title, more) => ({ id, title, about: '', host: 'vnexpress.net', at: ago(id * 37), guessed: false, seen: false, readable: true, picture: false, kept: false, sites: ['VnExpress'], topics: [], summary: null, grade: NO_GRADE, also: [], ...more });

export const PAPERS = [['VnExpress', 'vnexpress.net'], ['Tuổi Trẻ', 'tuoitre.vn'], ['Thanh Niên', 'thanhnien.vn'], ['VietNamNet', 'vietnamnet.vn'],
  ['The Hacker News', 'thehackernews.com', true], ['TechCrunch', 'techcrunch.com', true], ['The Verge', 'theverge.com', true], ["Tom's Hardware", 'tomshardware.com', true], ['9to5Mac', '9to5mac.com', true], ['Electrek', 'electrek.co', true], ['Space.com', 'space.com', true], ['ScienceDaily', 'sciencedaily.com', true], ['Eurogamer', 'eurogamer.net', true]].map(([name, host, tech = false]) => ({ name, host, tech }));

/** A wide and a tall one: the page cuts both to the same size. */
const picture = (id) => `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="${id === 1 ? 400 : 240}" height="${id === 1 ? 210 : 400}"><rect width="400" height="400" fill="#8fb3c9"/><circle cx="150" cy="150" r="70" fill="#f3d27a"/><path d="M0 210L120 120L260 230L400 140V400H0z" fill="#4f7a5b"/></svg>`)}`;

const LONG = 'Báo cáo đầy đủ về tình hình xuất nhập khẩu nông sản, thuỷ sản và đồ gỗ của các tỉnh đồng bằng sông Cửu Long trong mười hai tháng qua, cùng dự báo của các hiệp hội cho năm tới';
export const SUMMARY = { points: ['Lãi suất tiền gửi kỳ hạn 12 tháng giảm còn 5,2% một năm từ ngày 2/1.', 'Bốn ngân hàng lớn cùng điều chỉnh, các ngân hàng nhỏ giữ nguyên.', 'Lãi suất cho vay mua nhà chưa thay đổi.'], cut: false };

const ITEMS = [
  item(1, 'Bốn ngân hàng lớn cùng giảm lãi suất tiền gửi từ đầu năm', { picture: true, about: 'Mức cao nhất cho kỳ hạn 12 tháng còn 5,2% một năm. Nhiều người gửi tiết kiệm chuyển sang kỳ hạn dài để giữ mức cũ, trong khi các ngân hàng nhỏ chưa công bố thay đổi nào và cho biết sẽ chờ thêm tín hiệu của thị trường trong quý đầu năm.', topics: ['Lãi suất'], also: [{ id: 101, site: 'Tuổi Trẻ' }, { id: 102, site: 'Báo Kinh tế và Đời sống' }] }),
  item(2, 'Giá xăng giảm lần thứ ba liên tiếp', { picture: true, host: 'tuoitre.vn', sites: ['Tuổi Trẻ'], about: 'Giá mới áp dụng từ 15 giờ chiều nay.' }),
  item(4, LONG, { picture: true, seen: true, topics: ['Xuất nhập khẩu nông sản'], summary: { ...SUMMARY, cut: true } }),
  item(9, 'Thông báo lịch nghỉ Tết của khu công nghiệp', { host: 'khucongnghiep.example.vn', sites: ['khucongnghiep.example.vn'], guessed: true, seen: true, readable: false }),
  item(60, '<b>Chèn thẻ</b> trong tiêu đề vẫn chỉ là chữ', { seen: true }),
];

export function fakeNews(changes = {}) {
  return {
    sites: [site(1, 'VnExpress', { host: 'vnexpress.net', unseen: 1 }), site(2, 'Tuổi Trẻ', { host: 'tuoitre.vn', unseen: 2 }), site(3, 'khucongnghiep.example.vn', { by_links: true })],
    topics: [{ id: 1, name: 'Lãi suất', words: 'lãi suất, tiền gửi, ngân hàng nhà nước', unseen: 1 }, { id: 2, name: 'Xuất nhập khẩu nông sản', words: '', unseen: 0 }],
    items: ITEMS,
    more: true,
    updated_at: ago(12),
    working: false,
    ask: '', // another website that the next one leads to
    ...changes,
  };
}

/** Websites about technology, in English. */
export const TECHNOLOGY = fakeNews({
  sites: [site(1, 'VnExpress', { host: 'vnexpress.net' }), ...PAPERS.filter(({ tech }) => tech).slice(0, 4).map((one, i) => site(10 + i, one.name, { ...one, unseen: i }))],
  topics: [{ id: 1, name: 'Bảo mật', words: 'bảo mật, malware', unseen: 2 }, { id: 2, name: 'AI', words: 'AI', unseen: 1 }],
  items: [
    item(1, 'Build service fixes a flaw that let strangers run code', { picture: true, grade: grade('critical', { score: 9.8 }), also: [{ id: 101, site: 'TechCrunch' }], host: 'thehackernews.com', sites: ['The Hacker News'], topics: ['Bảo mật'], about: 'An example of an article about security, which the app shows in the language it was written in.' }),
    item(2, 'AI finds its way into small offices', { host: 'techcrunch.com', sites: ['TechCrunch'], topics: ['AI'], about: 'An example of an article without a picture.' }),
    item(3, 'Shop software loses customer data', { host: 'thehackernews.com', sites: ['The Hacker News'], topics: ['Bảo mật'], grade: grade('high', { words: 'customer data', by_ai: true }) }),
    item(5, 'New malware copies a calculator', { host: 'thehackernews.com', sites: ['The Hacker News'], grade: grade('medium', { words: 'malware' }) }),
    item(6, 'Printer driver gets a small fix', { host: 'thehackernews.com', sites: ['The Hacker News'], grade: grade('low', { score: 2.1 }) }),
    item(4, 'Giá xăng giảm lần thứ ba liên tiếp', { seen: true }),
  ],
});

export const TROUBLE = fakeNews({
  sites: [
    site(1, 'VnExpress', { host: 'vnexpress.net', unseen: 1 }),
    site(4, 'baodientu.example.vn', { error: 'page_missing', reason_vi: 'Không tìm thấy trang này. Địa chỉ có thể đã đổi.' }),
    site(5, 'Báo Kinh tế và Đời sống', { host: 'kinhte.example.vn', subdomains: true, error: 'news_outside', moved: 'tin.kinhte-moi.example.vn', reason_vi: 'Trang này đã chuyển sang một trang khác.' }),
  ],
});

export const CHANGES_NEWS = new Set(['Follow', 'AllowMoved', 'Unfollow', 'SaveTopic', 'DropTopic', 'Update', 'Summarize', 'Review', 'Open', 'SeenAll'].map((name) => `NewsService.${name}`));

export function newsCalls(state) {
  const news = { ...state.news }; // a view is opened several times, each time as it was
  const change = (id, to) => (news.items = news.items.map((one) => (one.id === id ? { ...one, ...to } : one)));
  const shown = ({ site: from, topic, tech }) => {
    if (tech) return news.items.filter((one) => news.sites.some(({ name, tech }) => tech && one.sites.includes(name)));
    const wanted = from ? news.sites.find((one) => one.id === from)?.name : news.topics.find((one) => one.id === topic)?.name;
    return wanted ? news.items.filter((one) => (from ? one.sites : one.topics).includes(wanted)) : news.items;
  };
  return {
    'NewsService.View': (filter) => ({ sites: news.sites, topics: news.topics, items: shown(filter), more: news.more && !filter.site && !filter.topic && !filter.tech, unseen: 2, updated_at: news.sites.length ? news.updated_at : null, working: news.working }),
    'NewsService.Follow': (address, subdomains, also) => {
      if (news.ask && !also.includes(news.ask)) return { site: 0, ask: news.ask };
      const id = 20 + news.sites.length;
      news.sites = [...news.sites, site(id, address, { ...PAPERS.find(({ host }) => host === address), host: address, subdomains })];
      return { site: id, ask: '' };
    },
    'NewsService.AllowMoved': (id) => ((news.sites = news.sites.map((one) => (one.id === id ? { ...one, moved: '', error: '', reason_vi: '' } : one))), true),
    'NewsService.Unfollow': (id) => ((news.sites = news.sites.filter((one) => one.id !== id)), true),
    'NewsService.SaveTopic': (id, name, words) => ((news.topics = id ? news.topics.map((one) => (one.id === id ? { ...one, name, words } : one)) : [...news.topics, { id: 9, name, words, unseen: 0 }]), true),
    'NewsService.DropTopic': (id) => ((news.topics = news.topics.filter((one) => one.id !== id)), true),
    'NewsService.Update': () => true,
    'NewsService.Picture': (id) => (id === 4 ? '' : picture(id)), // one that could not be had
    'NewsService.Review': () => ({ read: 20, changed: 4 }),
    'NewsService.Summarize': (id) => (change(id, { summary: SUMMARY }), SUMMARY),
    'NewsService.Open': (id) => (change(id, { seen: true }), state.opened.push(id), true),
    'NewsService.SeenAll': () => ((news.items = news.items.map((one) => ({ ...one, seen: true }))), true),
  };
}
