const nuoyingStateKey = 'nuoying_site_state_v7';
const pendingToastKey = 'nuoying_pending_toast';

const catalogs = {
  templates: [
    { id: 'korean-minimal', templateId: 1, name: '闊╁紡绠€绾?, tag: '棣栨帹', category: 'hot', desc: '濡嗛€犲共鍑€銆侀潰閮ㄥ閿欑巼楂橈紝鏈€閫傚悎棣栧崟璇曟媿銆?, fit: '閫傚悎棣栨杞寲 / 鍍忔湰浜轰紭鍏?, scene: '绾壊褰辨 + 鏌斿厜绐楁櫙', eta: '2 鍒嗛挓棰勮', level: 'normal' },
    { id: 'garden-story', templateId: 2, name: '妫郴鑽夊潽', tag: '楂樿浆鍖?, category: 'outdoor', desc: '鑷劧鍏変笌鑽夊潽鍦烘櫙鏇村鏄撹鐢ㄦ埛瑙夊緱娓╂煍銆佺湡瀹炪€?, fit: '閫傚悎鎯呬荆鎰?/ 绀句氦鍒嗕韩', scene: '鑽夊潽 + 鑺辫壓 + 鍗堝悗閫嗗厜', eta: '3 鍒嗛挓棰勮', level: 'normal' },
    { id: 'chinese-ceremony', templateId: 3, name: '涓紡绂ф湇', tag: '鎵撳嵃鍙嬪ソ', category: 'print', desc: '閫傚悎楂樺鍗曚环涓庣嚎涓嬫墦鍗帮紝灏侀潰鎰熷己銆?, fit: '閫傚悎鎽嗗彴 / 鐖舵瘝闀胯緢鍋忓ソ', scene: '绂у爞 + 榫欏嚖瑜?+ 澶х孩甯冩櫙', eta: '4 鍒嗛挓棰勮', level: 'premium' },
    { id: 'light-luxury', templateId: 4, name: '杞诲ア涓荤罕', tag: '浼氬憳涓撲韩', category: 'vip', desc: '绀兼湇灞傛鏇翠赴瀵岋紝閫傚悎鍋氫富瑙嗚鍜岄鍥炬垚浜ゃ€?, fit: '閫傚悎灏侀潰鍥?/ 楂樼骇鎰?, scene: '楂樺畾绀兼湇 + 閲戝睘妫氭媿', eta: '3 鍒嗛挓棰勮', level: 'premium' },
    { id: 'beach-sunset', templateId: 5, name: '娴疯竟鏃ヨ惤', tag: '姘涘洿鎰?, category: 'outdoor', desc: '鍋忕數褰辨劅锛岄€傚悎鍋氬樊寮傚寲妯℃澘鍜岄珮鍒嗕韩鐜囦紶鎾€?, fit: '閫傚悎骞磋交瀹㈢兢 / 鎯呯华姘涘洿', scene: '鏃ヨ惤娴峰哺 + 闀垮ご绾?, eta: '4 鍒嗛挓棰勮', level: 'premium' },
    { id: 'city-night', templateId: 6, name: '鍩庡競澶滄櫙', tag: '鏂伴鏍?, category: 'hot', desc: '閫傚悎鍐呭浼犳挱 / 骞磋交鍖栥€?, fit: '閫傚悎鍐呭浼犳挱 / 骞磋交鍖?, scene: '鍩庡競鍏夋枒 + 澶滄櫙琛楁媿', eta: '3 鍒嗛挓棰勮', level: 'normal' },
  ],
  results: [
    { id: 'result-a', name: '鏂规 A', badge: '鍍忔湰浜?, desc: '浜虹墿涓€鑷存€ф渶鑷劧锛岄€傚悎鐩存帴绮句慨銆?, score: '92%' },
    { id: 'result-b', name: '鏂规 B', badge: '鏋勫浘浼樺厛', desc: '鏋勫浘鏇磋垝灞曪紝閫傚悎鍋氬皝闈㈠拰妯増娴锋姤銆?, score: '89%' },
    { id: 'result-c', name: '鏂规 C', badge: '姘涘洿鏈€浣?, desc: '姘涘洿鍏夊奖鏇村己锛岄€傚悎绀句氦骞冲彴鍒嗕韩銆?, score: '90%' },
    { id: 'result-d', name: '鏂规 D', badge: '鎵撳嵃鎺ㄨ崘', desc: '鏋勫浘绋炽€佺暀鐧借冻锛岄€傚悎鎵撳嵃涓庣浉鍐屾帓鐗堛€?, score: '88%' },
  ],
  creditPlans: [
    { id: 'credit-lite', name: '鍗曟绮句慨鍖?, desc: '閫傚悎鍏堥獙璇佹垚浜ら摼璺紝棣栨湡鏈€瀹规槗鍗栥€?, points: '璧犻€?18 绉垎', deliverables: '1 寮犻珮娓?+ 鍩虹绮句慨 + 鐢靛瓙涓嬭浇' },
    { id: 'credit-standard', name: '鏍囧噯鎴愪氦鍖?, desc: '閫傚悎浣滀负榛樿涓绘帹濂楅锛屾彁楂樺鍗曚环銆?, points: '璧犻€?42 绉垎', deliverables: '4 寮犻珮娓?+ 鎺掔増娴锋姤 + 鐢靛瓙涓嬭浇' },
    { id: 'credit-print', name: '鎵撳嵃鍔犲€煎寘', desc: '鐢ㄤ簬楠岃瘉鎵撳嵃杞寲涓庣嚎涓嬩氦浠樿兘鍔涖€?, points: '璧犻€?66 绉垎', deliverables: '8 寮犻珮娓?+ 鎵撳嵃鎺掔増 + 鐩告浼樻儬鍒? },
  ],
  subscriptionPlans: [
    { id: 'sub-month', name: '鏈堝害浼氬憳', desc: '閫傚悎楂橀鐢ㄦ埛锛岄鏈熷彲浠ュ厛鍗栬繖涓€妗ｃ€?, points: '姣忔湀杩?120 绉垎', deliverables: '浼樺厛闃熷垪 + 妯℃澘鎶㈠厛鐢?+ 鎵撳嵃 95 鎶? },
    { id: 'sub-quarter', name: '瀛ｅ害浼氬憳', desc: '閫傚悎鎽勫奖宸ヤ綔瀹ゅ拰鍐呭鍒涗綔鑰呫€?, points: '姣忓杩?420 绉垎', deliverables: '鏋侀€熺敓鎴?+ 涓撳睘瀹㈡湇 + 鎵撳嵃 9 鎶? },
  ],
  printOptions: [
    { id: 'digital-only', name: '浠呯數瀛愪氦浠?, desc: '鍏堟嬁鐢靛瓙鐗堬紝閫傚悎浣庨棬妲涙垚浜ゃ€? },
    { id: 'print-basic', name: 'A4 绮句慨鎵撳嵃', desc: '鍚?4 寮犵簿淇墦鍗颁笌闃叉按鍖呰銆? },
    { id: 'print-album', name: '杞荤浉鍐岀ぜ鐩?, desc: '鍚?12P 鐩稿唽鎺掔増涓庣ぜ鐩掑寘瑁呫€? },
  ],
  paymentMethods: [
    { id: 'wechat_pay', name: '寰俊鏀粯', provider: 'wechatpay', category: 'wallet', checkoutMode: 'redirect', desc: '閫傚悎涓浗澶ч檰 H5 涓庡皬绋嬪簭鏀粯銆? },
    { id: 'alipay', name: '鏀粯瀹?, provider: 'alipay', category: 'wallet', checkoutMode: 'redirect', desc: '閫傚悎涓浗澶ч檰缃戦〉涓庣Щ鍔ㄦ敮浠樸€? },
    { id: 'stripe_card', name: '閾惰鍗?, provider: 'stripe', category: 'card', checkoutMode: 'hosted', desc: '鏀寔鍏ㄧ悆涓昏淇＄敤鍗′笌鍊熻鍗°€? },
    { id: 'paypal', name: 'PayPal', provider: 'paypal', category: 'wallet', checkoutMode: 'redirect', desc: '閫傚悎鍏ㄧ悆璺ㄥ鏁板瓧鍟嗗搧鏀粯銆? },
    { id: 'apple_pay', name: 'Apple Pay', provider: 'stripe', category: 'wallet', checkoutMode: 'hosted', desc: '閫傚悎鑻规灉璁惧涓婄殑蹇嵎鏀粯銆? },
    { id: 'google_pay', name: 'Google Pay', provider: 'stripe', category: 'wallet', checkoutMode: 'hosted', desc: '閫傚悎瀹夊崜璁惧涓婄殑蹇嵎鏀粯銆? },
  ],
};

const defaultState = {
  groomUploaded: false,
  brideUploaded: false,
  groomAssetIds: [],
  brideAssetIds: [],
  groomLastUpload: null,
  brideLastUpload: null,
  authorizationChecked: false,
  selectedTemplate: null,
  selectedTemplateId: null,
  selectedResult: null,
  selectedPlan: null,
  billingMode: 'credits',
  selectedPrintOption: 'digital-only',
  selectedPaymentMethod: 'wechat_pay',
  selectedCountry: 'CN',
  selectedCurrency: 'CNY',
  refinementLevel: 'natural',
  generated: false,
  purchased: false,
  subscriptionActive: false,
  creditsBalance: 18,
  generationCount: 0,
  latestOrderId: null,
  latestBackendOrderNo: null,
  latestPaymentNo: null,
  latestCheckoutUrl: null,
  latestPaymentProvider: null,
  latestPaymentProviderMode: null,
  latestPaymentStatus: null,
  latestPaymentFailureReason: null,
  lastGeneratedAt: null,
  lastPurchasedAt: null,
  downloadCount: 0,
  printRequested: false,
  orderHistory: [],
  fulfillmentOrders: [],
  currentJobId: null,
  currentJobNo: null,
  currentJobStatus: null,
  currentJobProgress: 0,
  currentStage: null,
  currentJobType: 'preview',
  lastHDJobId: null,
  lastHDJobNo: null,
  lastHDJobStatus: null,
  lastHDJobProgress: 0,
  lastHDJobType: null,
  accessToken: null,
  refreshToken: null,
  currentUser: null,
  demoRole: 'customer',
  demoUserId: 1,
  locale: null,
  theme: 'system',
};

function getState() {
  try {
    const raw = localStorage.getItem(nuoyingStateKey);
    return raw ? { ...defaultState, ...JSON.parse(raw) } : { ...defaultState };
  } catch {
    return { ...defaultState };
  }
}

function setState(next) {
  localStorage.setItem(nuoyingStateKey, JSON.stringify(next));
}

function patchState(partial) {
  const next = { ...getState(), ...partial };
  setState(next);
  return next;
}

function resetState() {
  setState({ ...defaultState });
}

function queueToast(message) {
  sessionStorage.setItem(pendingToastKey, message);
}

function consumeToast() {
  const message = sessionStorage.getItem(pendingToastKey);
  if (message) {
    sessionStorage.removeItem(pendingToastKey);
    setTimeout(() => toast(message), 120);
  }
}

function t(text) {
  if (text == null) return '';
  const source = String(text);
  return window.NuoyingExperience?.translateText?.(source) || source;
}

function tf(text, vars = {}) {
  let output = t(text);
  Object.entries(vars).forEach(([key, value]) => {
    output = output.split(`{${key}}`).join(value == null ? '' : String(value));
  });
  return output;
}

function toast(message) {
  const toastEl = document.getElementById('toast');
  if (!toastEl) return;
  toastEl.textContent = t(message);
  toastEl.classList.add('show');
  clearTimeout(window.__nuoyingToastTimer);
  window.__nuoyingToastTimer = setTimeout(() => {
    toastEl.classList.remove('show');
  }, 2200);
}

function markActiveNav(page) {
  document.querySelectorAll('[data-nav]').forEach((item) => {
    item.classList.toggle('active', item.dataset.nav === page);
  });
}

function go(page) {
  window.location.href = page;
}

function getTemplateById(id) {
  return catalogs.templates.find((item) => item.id === id) || null;
}

function getTemplateByTemplateId(templateId) {
  return catalogs.templates.find((item) => item.templateId === templateId) || null;
}

function getPlanById(id) {
  const plans = [...catalogs.creditPlans, ...catalogs.subscriptionPlans];
  return plans.find((item) => item.id === id) || null;
}

function getPrintOptionById(id) {
  return catalogs.printOptions.find((item) => item.id === id) || null;
}

function getPaymentMethodById(id) {
  return catalogs.paymentMethods.find((item) => item.id === id) || null;
}

function currentStepLabel(state = getState()) {
  if (state.purchased) return t('\u5df2\u5b8c\u6210\u8d2d\u4e70');
  if (state.generated && state.selectedResult) return t('\u5f85\u652f\u4ed8\u89e3\u9501');
  if (state.generated) return t('\u5f85\u9009\u62e9\u9884\u89c8');
  if (state.selectedTemplate) return t('\u5f85\u751f\u6210\u9884\u89c8');
  if (state.groomUploaded && state.brideUploaded) return t('\u5f85\u9009\u62e9\u6a21\u677f');
  return t('\u5f85\u4e0a\u4f20\u7d20\u6750');
}

function flowProgress(state = getState()) {
  let progress = 1;
  if (state.groomUploaded && state.brideUploaded) progress = 2;
  if (state.selectedTemplate) progress = 3;
  if (state.generated && state.selectedResult) progress = 4;
  if (state.purchased) progress = 5;
  return progress;
}

function createOrderId() {
  const stamp = Date.now().toString().slice(-8);
  return `NY${stamp}`;
}

function formatLocalTime(date = new Date()) {
  const locale = window.NuoyingExperience?.getIntlLocale?.() || 'zh-CN';
  return new Date(date).toLocaleString(locale, { hour12: false });
}

const fulfillmentStageCatalog = {
  awaiting_payment: { label: '寰呮敮浠?, tone: 'slate', desc: '璁㈠崟灏氭湭鏀粯瀹屾垚锛屾殏涓嶈繘鍏ュ饱绾︺€? },
  pending_review: { label: '寰呭鏍?, tone: 'warning', desc: '宸叉敮浠橈紝绛夊緟纭绱犳潗銆佹ā鏉夸笌鎵撳嵃闇€姹傘€? },
  queued_for_print: { label: '寰呮帓浜?, tone: 'warning', desc: '璁㈠崟宸茶繘鍏ユ墦鍗伴槦鍒楋紝绛夊緟鎺掔増涓庡嚭鐗囥€? },
  printing: { label: '鎵撳嵃涓?, tone: 'accent', desc: '姝ｅ湪鎵ц鎵撳嵃涓庡悗鏈熷嚭鐗囥€? },
  qc_review: { label: '璐ㄦ涓?, tone: 'accent', desc: '姝ｅ湪鏍￠獙鎴愮墖銆佽壊褰┿€佽鍒囦笌鍖呰淇℃伅銆? },
  ready_to_ship: { label: '寰呭彂璐?, tone: 'warning', desc: '璐ㄦ閫氳繃锛岀瓑寰呭綍鍏ョ墿娴佸崟鍙蜂笌浜や粯銆? },
  shipped: { label: '宸插彂璐?, tone: 'accent', desc: '鐗╂祦鍗曞凡鍒涘缓锛屾鍦ㄨ繍杈撻€斾腑銆? },
  delivered: { label: '宸茬鏀?, tone: 'success', desc: '绾歌川濠氱収鎴栫數瀛愭垚鐗囧凡浜や粯瀹屾垚銆? },
  issue_hold: { label: '寮傚父鎷︽埅', tone: 'danger', desc: '灞ョ害寮傚父锛岄渶瑕佷汉宸ヤ粙鍏ュ鐞嗐€? },
  digital_preparing: { label: '鐢靛瓙浜や粯澶勭悊涓?, tone: 'accent', desc: '姝ｅ湪鍑嗗楂樻竻鐢靛瓙鎴愮墖涓庝笅杞藉寘銆? },
  digital_ready: { label: '鐢靛瓙鎴愮墖鍙笅杞?, tone: 'success', desc: '楂樻竻鐢靛瓙鎴愮墖宸插彲涓嬭浇銆? },
  canceled: { label: '宸插彇娑?, tone: 'danger', desc: '灞ョ害宸插彇娑堛€? },
};

function getFulfillmentStageMeta(stage = 'pending_review') {
  const meta = fulfillmentStageCatalog[stage] || fulfillmentStageCatalog.pending_review;
  return {
    ...meta,
    label: t(meta.label),
    desc: t(meta.desc),
  };
}

function getFulfillmentKey(order) {
  if (!order) return null;
  return order.backendOrderNo || order.id || null;
}

function buildFulfillmentHistory(stage, note = '') {
  const meta = getFulfillmentStageMeta(stage);
  return {
    stage,
    label: meta.label,
    note: note || meta.desc,
    time: formatLocalTime(),
  };
}

function findOrderForFulfillment(orderRef) {
  const state = getState();
  if (!orderRef) {
    return state.orderHistory.find((item) => item.paymentStatus === 'paid') || state.orderHistory[0] || null;
  }
  if (typeof orderRef === 'object') {
    return orderRef;
  }
  return state.orderHistory.find((item) => (
    item.id === orderRef
    || item.backendOrderNo === orderRef
    || item.paymentNo === orderRef
  )) || null;
}

function getFulfillmentByOrder(orderRef) {
  const order = findOrderForFulfillment(orderRef);
  if (!order) return null;
  const state = getState();
  const orderKey = getFulfillmentKey(order);
  return (state.fulfillmentOrders || []).find((item) => item.orderKey === orderKey) || null;
}

function upsertFulfillmentRecord(record) {
  const state = getState();
  const records = Array.isArray(state.fulfillmentOrders) ? state.fulfillmentOrders : [];
  const index = records.findIndex((item) => item.orderKey === record.orderKey);
  const nextRecords = index >= 0
    ? [...records.slice(0, index), record, ...records.slice(index + 1)]
    : [record, ...records];
  patchState({ fulfillmentOrders: nextRecords.slice(0, 20) });
  return record;
}

function ensureFulfillmentForOrder(orderRef, extra = {}) {
  const order = findOrderForFulfillment(orderRef);
  if (!order) return null;

  const existing = getFulfillmentByOrder(order);
  if (existing) {
    return extra && Object.keys(extra).length ? updateFulfillmentRecord(order, extra) : existing;
  }

  const deliveryType = order.printOptionId === 'digital-only' ? 'digital' : 'print';
  const stage = order.paymentStatus === 'paid'
    ? (deliveryType === 'digital' ? 'digital_preparing' : 'pending_review')
    : 'awaiting_payment';
  const meta = getFulfillmentStageMeta(stage);
  const createdAt = formatLocalTime();
  const record = {
    orderKey: getFulfillmentKey(order),
    orderId: order.id,
    backendOrderNo: order.backendOrderNo || null,
    paymentNo: order.paymentNo || null,
    planName: order.planName,
    templateName: order.templateName,
    resultName: order.resultName,
    printOption: order.printOption,
    printOptionId: order.printOptionId,
    paymentStatus: order.paymentStatus,
    paymentProvider: order.paymentProvider,
    country: order.country,
    currency: order.currency,
    deliveryType,
    stage,
    stageLabel: meta.label,
    stageTone: meta.tone,
    note: extra.note || meta.desc,
    carrier: extra.carrier || null,
    trackingNo: extra.trackingNo || null,
    recipientName: extra.recipientName || '婕旂ず鐢ㄦ埛',
    recipientPhone: extra.recipientPhone || '+86 138 0000 0000',
    region: extra.region || (order.country === 'CN' ? '涓浗澶ч檰' : 'Global'),
    city: extra.city || (order.country === 'CN' ? '涓婃捣' : 'Singapore'),
    addressLine1: extra.addressLine1 || (order.country === 'CN' ? '闈欏畨鍖虹ず渚嬭矾 88 鍙? : '1 Demo Street'),
    postalCode: extra.postalCode || (order.country === 'CN' ? '200040' : '048581'),
    slaText: extra.slaText || (deliveryType === 'digital' ? '棰勮 5 - 20 鍒嗛挓浜や粯鐢靛瓙鎴愮墖' : '棰勮 2 - 5 涓伐浣滄棩瀹屾垚鎵撳嵃涓庡瘎閫?),
    history: [buildFulfillmentHistory(stage, extra.note)],
    createdAt,
    updatedAt: createdAt,
  };

  return upsertFulfillmentRecord(record);
}

function updateFulfillmentRecord(orderRef, extra = {}) {
  const order = findOrderForFulfillment(orderRef);
  if (!order) return null;

  const base = getFulfillmentByOrder(order) || ensureFulfillmentForOrder(order);
  if (!base) return null;

  const next = {
    ...base,
    ...extra,
    paymentStatus: extra.paymentStatus || order.paymentStatus || base.paymentStatus,
    updatedAt: formatLocalTime(),
  };

  if (extra.stage && extra.stage !== base.stage) {
    const meta = getFulfillmentStageMeta(extra.stage);
    next.stageLabel = meta.label;
    next.stageTone = meta.tone;
    next.history = [
      buildFulfillmentHistory(extra.stage, extra.timelineNote || extra.note || meta.desc),
      ...(base.history || []),
    ];
  }

  return upsertFulfillmentRecord(next);
}

function updateFulfillmentStage(orderRef, stage, extra = {}) {
  return updateFulfillmentRecord(orderRef, { ...extra, stage });
}

function buildOrderSnapshot(state, extra = {}) {
  const planId = extra.planId || state.selectedPlan;
  const printOptionId = extra.printOptionId || state.selectedPrintOption;
  const paymentMethodCode = extra.paymentMethodCode || state.selectedPaymentMethod;
  const templateId = extra.templateId || extra.templateCode || state.selectedTemplate;
  const resultId = extra.resultId || extra.resultCode || state.selectedResult;
  const billingMode = extra.billingMode || state.billingMode;

  const plan = getPlanById(planId);
  const printOption = getPrintOptionById(printOptionId);
  const paymentMethod = getPaymentMethodById(paymentMethodCode);
  if ((!plan && !extra.planName) || (!printOption && !extra.printOptionName && !extra.printOption) || (!paymentMethod && !paymentMethodCode) || !resultId) {
    return null;
  }

  return {
    id: extra.id || createOrderId(),
    planId: planId || plan?.id || null,
    planName: extra.planName || plan?.name || '-',
    paymentMethodCode: paymentMethodCode || paymentMethod?.id || null,
    paymentMethod: extra.paymentMethodName || extra.paymentMethod || paymentMethod?.name || paymentMethodCode || '-',
    paymentProvider: extra.paymentProvider || paymentMethod?.provider || state.latestPaymentProvider || null,
    providerMode: extra.providerMode || null,
    backendOrderNo: extra.backendOrderNo || null,
    paymentNo: extra.paymentNo || null,
    checkoutUrl: extra.checkoutUrl || state.latestCheckoutUrl || null,
    currency: extra.currency || state.selectedCurrency,
    country: extra.country || state.selectedCountry,
    billingMode,
    printOptionId: printOptionId || printOption?.id || null,
    printOption: extra.printOptionName || extra.printOption || printOption?.name || '-',
    templateId: templateId || null,
    templateName: extra.templateName || getTemplateById(templateId)?.name || '-',
    resultId,
    resultName: extra.resultName || catalogs.results.find((item) => item.id === resultId)?.name || '-',
    selectedResultAssetId: extra.selectedResultAssetId || catalogs.results.find((item) => item.id === resultId)?.assetId || null,
    paymentStatus: extra.paymentStatus || 'pending',
    paymentFailureReason: extra.paymentFailureReason || null,
    createdAt: extra.createdAt || formatLocalTime(),
  };
}

function sameOrderHistoryEntry(left, right) {
  if (!left || !right) return false;
  if (left.paymentNo && right.paymentNo && left.paymentNo === right.paymentNo) return true;
  if (left.backendOrderNo && right.backendOrderNo && left.backendOrderNo === right.backendOrderNo) return true;
  return false;
}

function mergeOrderHistory(records, candidate) {
  const list = Array.isArray(records) ? records : [];
  const existing = list.find((item) => sameOrderHistoryEntry(item, candidate)) || null;
  if (!existing) {
    return {
      order: candidate,
      items: [candidate, ...list].slice(0, 10),
      existing: null,
    };
  }

  const merged = {
    ...existing,
    ...candidate,
    id: existing.id || candidate.id,
    createdAt: existing.createdAt || candidate.createdAt,
  };

  return {
    order: merged,
    items: [merged, ...list.filter((item) => !sameOrderHistoryEntry(item, candidate))].slice(0, 10),
    existing,
  };
}

function recordPaymentAttempt(extra = {}) {
  const state = getState();
  const order = buildOrderSnapshot(state, extra);
  if (!order) {
    return false;
  }

  const { order: mergedOrder, items } = mergeOrderHistory(state.orderHistory, order);

  patchState({
    selectedPlan: mergedOrder.planId || state.selectedPlan,
    selectedPrintOption: mergedOrder.printOptionId || state.selectedPrintOption,
    selectedPaymentMethod: mergedOrder.paymentMethodCode || state.selectedPaymentMethod,
    selectedTemplate: mergedOrder.templateId || state.selectedTemplate,
    selectedResult: mergedOrder.resultId || state.selectedResult,
    selectedCountry: mergedOrder.country || state.selectedCountry,
    selectedCurrency: mergedOrder.currency || state.selectedCurrency,
    billingMode: mergedOrder.billingMode || state.billingMode,
    latestOrderId: mergedOrder.id,
    latestBackendOrderNo: mergedOrder.backendOrderNo || state.latestBackendOrderNo,
    latestPaymentNo: mergedOrder.paymentNo || state.latestPaymentNo,
    latestCheckoutUrl: mergedOrder.checkoutUrl || state.latestCheckoutUrl,
    latestPaymentProvider: mergedOrder.paymentProvider || state.latestPaymentProvider,
    latestPaymentStatus: mergedOrder.paymentStatus || state.latestPaymentStatus || 'pending',
    latestPaymentFailureReason: extra.paymentFailureReason || state.latestPaymentFailureReason || null,
    orderHistory: items,
  });

  return mergedOrder;
}

function completePurchase(extra = {}) {
  const state = getState();
  const planId = extra.planId || state.selectedPlan;
  const plan = getPlanById(planId);
  if (!plan) {
    return false;
  }

  const nextCredits = (extra.billingMode || state.billingMode) === 'subscription'
    ? state.creditsBalance + (plan.id === 'sub-month' ? 120 : 420)
    : state.creditsBalance + (plan.id === 'credit-lite' ? 18 : plan.id === 'credit-standard' ? 42 : 66);

  const order = buildOrderSnapshot(state, {
    ...extra,
    paymentStatus: extra.paymentStatus || 'paid',
    paymentFailureReason: null,
  });
  if (!order) {
    return false;
  }

  const { order: mergedOrder, items, existing } = mergeOrderHistory(state.orderHistory, order);
  const alreadyPaid = existing && existing.paymentStatus === 'paid';

  patchState({
    purchased: true,
    subscriptionActive: mergedOrder.billingMode === 'subscription' ? true : state.subscriptionActive,
    creditsBalance: alreadyPaid ? state.creditsBalance : nextCredits,
    selectedPlan: mergedOrder.planId || state.selectedPlan,
    selectedPrintOption: mergedOrder.printOptionId || state.selectedPrintOption,
    selectedPaymentMethod: mergedOrder.paymentMethodCode || state.selectedPaymentMethod,
    selectedTemplate: mergedOrder.templateId || state.selectedTemplate,
    selectedResult: mergedOrder.resultId || state.selectedResult,
    selectedCountry: mergedOrder.country || state.selectedCountry,
    selectedCurrency: mergedOrder.currency || state.selectedCurrency,
    billingMode: mergedOrder.billingMode || state.billingMode,
    latestOrderId: mergedOrder.id,
    latestBackendOrderNo: mergedOrder.backendOrderNo || state.latestBackendOrderNo,
    latestPaymentNo: mergedOrder.paymentNo || state.latestPaymentNo,
    latestCheckoutUrl: mergedOrder.checkoutUrl || state.latestCheckoutUrl,
    latestPaymentProvider: mergedOrder.paymentProvider || state.latestPaymentProvider,
    latestPaymentStatus: mergedOrder.paymentStatus || 'paid',
    latestPaymentFailureReason: null,
    lastPurchasedAt: alreadyPaid ? (state.lastPurchasedAt || mergedOrder.createdAt) : mergedOrder.createdAt,
    orderHistory: items,
  });

  ensureFulfillmentForOrder(mergedOrder.id);

  return mergedOrder;
}

function demoDownload() {
  const state = getState();
  if (!state.purchased) return false;
  patchState({ downloadCount: state.downloadCount + 1 });
  return true;
}

function demoPrintRequest() {
  const state = getState();
  if (!state.purchased) return false;
  patchState({ printRequested: true });
  const latestPaidOrder = state.orderHistory.find((item) => item.paymentStatus === 'paid');
  if (latestPaidOrder) {
    ensureFulfillmentForOrder(latestPaidOrder, { note: '鐢ㄦ埛宸叉彁浜ゆ墦鍗扮敵璇凤紝绛夊緟杩涘叆灞ョ害銆? });
  }
  return true;
}

async function request(path, options = {}) {
  const state = getState();
  const response = await fetch(path, {
    headers: {
      'Content-Type': 'application/json',
      ...(state.accessToken ? { Authorization: `Bearer ${state.accessToken}` } : {}),
      'X-Demo-User-Id': String(state.demoUserId || 1),
      'X-Demo-Role': String(state.currentUser?.role || state.demoRole || 'customer'),
      ...(options.headers || {}),
    },
    ...options,
  });

  let payload = null;
  try {
    payload = await response.json();
  } catch {
    payload = null;
  }

  if (!response.ok || !payload || payload.code !== 0) {
    throw new Error(payload?.message || '璇锋眰澶辫触');
  }

  return payload.data;
}

function saveAuthSession(result) {
  const nextUser = result?.user || null;
  return patchState({
    accessToken: result?.access_token || result?.accessToken || null,
    refreshToken: result?.refresh_token || result?.refreshToken || null,
    currentUser: nextUser,
    demoRole: nextUser?.role || getState().demoRole || 'customer',
    demoUserId: nextUser?.id || getState().demoUserId || 1,
  });
}

function clearAuthSession() {
  return patchState({
    accessToken: null,
    refreshToken: null,
    currentUser: null,
    demoRole: 'customer',
    demoUserId: 1,
  });
}

async function fetchCurrentUser() {
  return request('/api/v1/users/me');
}

async function loginByCode(target, code) {
  const normalizedTarget = String(target || '').trim();
  const normalizedCode = String(code || '').trim();
  const data = await request('/api/v1/auth/login/code', {
    method: 'POST',
    headers: normalizedTarget ? { 'X-Demo-User-Target': normalizedTarget } : {},
    body: JSON.stringify({ target: normalizedTarget, code: normalizedCode }),
  });
  saveAuthSession(data);
  return data;
}

async function refreshAuthSession() {
  const state = getState();
  if (!state.refreshToken) {
    throw new Error('\u5f53\u524d\u4f1a\u8bdd\u7f3a\u5c11 refresh token');
  }
  const data = await request('/api/v1/auth/refresh', {
    method: 'POST',
    body: JSON.stringify({ refresh_token: state.refreshToken }),
  });
  saveAuthSession(data);
  return data;
}

async function logoutAuthSession() {
  const state = getState();
  try {
    await request('/api/v1/auth/logout', {
      method: 'POST',
      body: JSON.stringify({ refresh_token: state.refreshToken }),
    });
  } finally {
    clearAuthSession();
  }
}

function normalizeTemplate(item) {
  return {
    id: item.code,
    templateId: item.id,
    name: item.name,
    tag: item.highlight_tag || (item.template_level === 'premium' ? '绮鹃€? : '鎺ㄨ崘'),
    category: item.category_code || 'all',
    desc: item.description,
    fit: item.fit || '閫傚悎鍙屼汉濠氱収鐢熸垚',
    scene: item.scene || 'AI 鍦烘櫙鍚堟垚',
    eta: item.eta_text || '3 鍒嗛挓棰勮',
    level: item.template_level || 'normal',
  };
}

function normalizePaymentMethod(item) {
  return {
    id: item.code,
    name: item.name,
    provider: item.provider,
    category: item.category,
    checkoutMode: item.checkout_mode,
    desc: item.description,
  };
}

async function fetchTemplates() {
  try {
    const data = await request('/api/v1/templates');
    if (Array.isArray(data.items) && data.items.length) {
      catalogs.templates = data.items.map(normalizeTemplate);
    }
    return catalogs.templates;
  } catch {
    return catalogs.templates;
  }
}

async function requestUploadToken(payload) {
  return request('/api/v1/assets/upload-token', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function registerAsset(payload) {
  return request('/api/v1/assets', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function fetchAssets(assetType = '') {
  const suffix = assetType ? `?asset_type=${encodeURIComponent(assetType)}` : '';
  return request(`/api/v1/assets${suffix}`);
}

async function performDirectUpload(token, file) {
  if (token.provider === 'mock-r2' || token.upload_url.includes('example-object-storage.local')) {
    await new Promise((resolve) => setTimeout(resolve, 450));
    return { ok: true, mocked: true };
  }

  const response = await fetch(token.upload_url, {
    method: token.upload_method || 'PUT',
    headers: {
      'Content-Type': file.type || 'application/octet-stream',
    },
    body: file,
  });

  if (!response.ok) {
    throw new Error('瀵硅薄瀛樺偍涓婁紶澶辫触');
  }

  return { ok: true, mocked: false };
}

async function readImageMeta(file) {
  return new Promise((resolve) => {
    const fallback = {
      width: 1200,
      height: 1600,
      fileSize: file.size || 0,
      fileName: file.name,
      contentType: file.type || 'application/octet-stream',
    };

    if (!file.type || !file.type.startsWith('image/')) {
      resolve(fallback);
      return;
    }

    const image = new Image();
    const url = URL.createObjectURL(file);
    image.onload = () => {
      resolve({
        width: image.naturalWidth || fallback.width,
        height: image.naturalHeight || fallback.height,
        fileSize: file.size || 0,
        fileName: file.name,
        contentType: file.type || 'application/octet-stream',
      });
      URL.revokeObjectURL(url);
    };
    image.onerror = () => {
      resolve(fallback);
      URL.revokeObjectURL(url);
    };
    image.src = url;
  });
}

async function uploadSelectedFile(role, file) {
  if (!file) {
    throw new Error('璇烽€夋嫨鍥剧墖鏂囦欢');
  }

  const roleMap = { groom: 'groom_photo', bride: 'bride_photo' };
  const assetType = roleMap[role];
  if (!assetType) {
    throw new Error('鏈煡绱犳潗瑙掕壊');
  }

  const meta = await readImageMeta(file);
  const token = await requestUploadToken({
    file_name: meta.fileName,
    content_type: meta.contentType,
    file_size: meta.fileSize,
    asset_type: assetType,
  });

  await performDirectUpload(token, file);

  const asset = await registerAsset({
    file_key: token.file_key,
    file_name: meta.fileName,
    asset_type: assetType,
    width: meta.width,
    height: meta.height,
    file_size: meta.fileSize,
  });

  const state = getState();
  const patch = role === 'groom'
    ? {
        groomUploaded: true,
        groomAssetIds: [asset.id, ...state.groomAssetIds.filter((item) => item !== asset.id)],
        groomLastUpload: { id: asset.id, fileName: asset.file_name, fileKey: asset.file_key, provider: token.provider, expiresAt: token.expires_at, width: asset.width, height: asset.height, fileSize: asset.file_size },
        purchased: false,
      }
    : {
        brideUploaded: true,
        brideAssetIds: [asset.id, ...state.brideAssetIds.filter((item) => item !== asset.id)],
        brideLastUpload: { id: asset.id, fileName: asset.file_name, fileKey: asset.file_key, provider: token.provider, expiresAt: token.expires_at, width: asset.width, height: asset.height, fileSize: asset.file_size },
        purchased: false,
      };

  patchState(patch);
  return { token, asset, meta };
}

async function uploadDemoAsset(role) {
  const fileName = role === 'groom' ? `groom-${Date.now()}.jpg` : `bride-${Date.now()}.jpg`;
  const file = new File([new Uint8Array([1, 2, 3])], fileName, { type: 'image/jpeg' });
  return uploadSelectedFile(role, file);
}

async function fetchPaymentMethods(country = getState().selectedCountry, currency = getState().selectedCurrency, billingMode = getState().billingMode) {
  try {
    const suffix = `?country=${encodeURIComponent(country)}&currency=${encodeURIComponent(currency)}&billing_mode=${encodeURIComponent(billingMode)}`;
    const data = await request(`/api/v1/payment-methods${suffix}`);
    if (Array.isArray(data.items) && data.items.length) {
      catalogs.paymentMethods = data.items.map(normalizePaymentMethod);
    }
    return catalogs.paymentMethods;
  } catch {
    return catalogs.paymentMethods;
  }
}

async function createBackendOrder(payload) {
  return request('/api/v1/orders', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function getBackendOrder(orderNo) {
  return request(`/api/v1/orders/${orderNo}`);
}

async function createCheckoutSession(payload) {
  return request('/api/v1/payments/checkout-sessions', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function getPaymentSession(paymentNo) {
  return request(`/api/v1/payments/${paymentNo}`);
}

async function confirmPaymentSession(paymentNo) {
  return request(`/api/v1/payments/${paymentNo}/confirm`, {
    method: 'POST',
  });
}

async function listBackendFulfillments() {
  return request('/api/v1/fulfillments');
}

async function ensureBackendFulfillment(orderNo) {
  return request('/api/v1/fulfillments/ensure', {
    method: 'POST',
    body: JSON.stringify({ order_no: orderNo }),
  });
}

async function getBackendFulfillment(orderNo) {
  return request(`/api/v1/fulfillments/${orderNo}`);
}

async function updateBackendFulfillment(orderNo, payload) {
  return request(`/api/v1/fulfillments/${orderNo}`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

async function getOpsOverview() {
  return request('/api/v1/ops/overview');
}

async function listOpsIssues() {
  return request('/api/v1/ops/issues');
}

async function updateOpsIssue(ticketNo, payload) {
  return request(`/api/v1/ops/issues/${ticketNo}`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

async function listRefunds() {
  return request('/api/v1/refunds');
}

async function createRefundRequest(payload) {
  return request('/api/v1/refunds', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function getReconciliationOverview() {
  return request('/api/v1/ops/reconciliation');
}

async function getAIGatewayOverview() {
  return request('/api/v1/ops/ai-gateway');
}

async function getAIGatewayConfig() {
  return request('/api/v1/ops/ai-gateway/config');
}

async function updateAIGatewayConfig(payload) {
  return request('/api/v1/ops/ai-gateway/config', {
    method: 'PUT',
    body: JSON.stringify(payload),
  });
}

async function testAIGatewayProvider(payload) {
  return request('/api/v1/ops/ai-gateway/config/test', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function simulateAIGateway(payload) {
  return request('/api/v1/ops/ai-gateway/simulate', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function triggerPaymentWebhook(provider, payload) {
  return request(`/api/v1/payments/webhooks/${provider}`, {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

async function createGenerationJob(overrides = {}) {
  const state = getState();
  const template = getTemplateById(overrides.templateId || state.selectedTemplate);
  const jobType = overrides.jobType || 'preview';
  const selectedResultAssetId = Number(overrides.selectedResultAssetId || catalogs.results.find((item) => item.id === state.selectedResult)?.assetId || 0);
  if (!template) {
    throw new Error('Please choose a template first');
  }
  if (jobType === 'preview' && (!state.groomAssetIds.length || !state.brideAssetIds.length)) {
    throw new Error('Please upload both source photos first');
  }
  if (jobType !== 'preview' && !selectedResultAssetId) {
    throw new Error('Please choose a result image to refine');
  }

  const data = await request('/api/v1/generation-jobs', {
    method: 'POST',
    body: JSON.stringify({
      template_id: template.templateId,
      groom_asset_ids: jobType === 'preview' ? state.groomAssetIds : [],
      bride_asset_ids: jobType === 'preview' ? state.brideAssetIds : [],
      selected_result_asset_id: jobType === 'preview' ? 0 : selectedResultAssetId,
      refinement_level: overrides.refinementLevel || state.refinementLevel,
      job_type: jobType,
      use_package_entitlement: state.billingMode === 'subscription',
      use_points: state.billingMode === 'credits',
    }),
  });

  patchState({
    currentJobId: data.id,
    currentJobNo: data.job_no,
    currentJobStatus: data.status,
    currentJobProgress: data.progress || 0,
    currentStage: data.stage || 'queued',
    currentJobType: data.job_type || jobType,
    generated: jobType === 'preview' ? false : state.generated,
    selectedResult: jobType === 'preview' ? null : state.selectedResult,
    purchased: jobType === 'preview' ? false : state.purchased,
    generationCount: state.generationCount + 1,
    lastHDJobId: jobType === 'preview' ? state.lastHDJobId : data.id,
    lastHDJobNo: jobType === 'preview' ? state.lastHDJobNo : data.job_no,
    lastHDJobStatus: jobType === 'preview' ? state.lastHDJobStatus : data.status,
    lastHDJobProgress: jobType === 'preview' ? state.lastHDJobProgress : (data.progress || 0),
    lastHDJobType: jobType === 'preview' ? state.lastHDJobType : jobType,
  });

  return data;
}

async function getGenerationJob(jobId) {
  return request(`/api/v1/generation-jobs/${jobId}`);
}

window.NuoyingSite = {
  catalogs,
  getState,
  patchState,
  resetState,
  saveAuthSession,
  clearAuthSession,
  fetchCurrentUser,
  loginByCode,
  refreshAuthSession,
  logoutAuthSession,
  toast,
  t,
  tf,
  go,
  consumeToast,
  markActiveNav,
  getTemplateById,
  getTemplateByTemplateId,
  getPlanById,
  getPrintOptionById,
  getPaymentMethodById,
  currentStepLabel,
  flowProgress,
  recordPaymentAttempt,
  completePurchase,
  demoDownload,
  demoPrintRequest,
  getFulfillmentStageMeta,
  getFulfillmentByOrder,
  ensureFulfillmentForOrder,
  updateFulfillmentRecord,
  updateFulfillmentStage,
  queueToast,
  fetchTemplates,
  requestUploadToken,
  registerAsset,
  fetchAssets,
  uploadSelectedFile,
  uploadDemoAsset,
  fetchPaymentMethods,
  createBackendOrder,
  getBackendOrder,
  createCheckoutSession,
  getPaymentSession,
  confirmPaymentSession,
  listBackendFulfillments,
  ensureBackendFulfillment,
  getBackendFulfillment,
  updateBackendFulfillment,
  getOpsOverview,
  listOpsIssues,
  updateOpsIssue,
  listRefunds,
  createRefundRequest,
  getReconciliationOverview,
  getAIGatewayOverview,
  getAIGatewayConfig,
  updateAIGatewayConfig,
  testAIGatewayProvider,
  simulateAIGateway,
  triggerPaymentWebhook,
  createGenerationJob,
  getGenerationJob,
  formatLocalTime,
};











