const nuoyingStateKey = 'nuoying_site_state_v7';
const pendingToastKey = 'nuoying_pending_toast';

const catalogs = {
  templates: [
    { id: 'korean-minimal', templateId: 1, name: '韩式简约', tag: '首推', category: 'hot', desc: '妆造干净、面部容错率高，最适合首单试拍。', fit: '适合首次转化 / 像本人优先', scene: '纯色影棚 + 柔光窗景', eta: '2 分钟预览', level: 'normal' },
    { id: 'garden-story', templateId: 2, name: '森系草坪', tag: '高转化', category: 'outdoor', desc: '自然光与草坪场景更容易让用户觉得温柔、真实。', fit: '适合情侣感 / 社交分享', scene: '草坪 + 花艺 + 午后逆光', eta: '3 分钟预览', level: 'normal' },
    { id: 'chinese-ceremony', templateId: 3, name: '中式禧服', tag: '打印友好', category: 'print', desc: '适合高客单价与线下打印，封面感强。', fit: '适合摆台 / 父母长辈偏好', scene: '禧堂 + 龙凤褂 + 大红布景', eta: '4 分钟预览', level: 'premium' },
    { id: 'light-luxury', templateId: 4, name: '轻奢主纱', tag: '会员专享', category: 'vip', desc: '礼服层次更丰富，适合做主视觉和首图成交。', fit: '适合封面图 / 高级感', scene: '高定礼服 + 金属棚拍', eta: '3 分钟预览', level: 'premium' },
    { id: 'beach-sunset', templateId: 5, name: '海边日落', tag: '氛围感', category: 'outdoor', desc: '偏电影感，适合做差异化模板和高分享率传播。', fit: '适合年轻客群 / 情绪氛围', scene: '日落海岸 + 长头纱', eta: '4 分钟预览', level: 'premium' },
    { id: 'city-night', templateId: 6, name: '城市夜景', tag: '新风格', category: 'hot', desc: '适合内容传播 / 年轻化。', fit: '适合内容传播 / 年轻化', scene: '城市光斑 + 夜景街拍', eta: '3 分钟预览', level: 'normal' },
  ],
  results: [
    { id: 'result-a', name: '方案 A', badge: '像本人', desc: '人物一致性最自然，适合直接精修。', score: '92%' },
    { id: 'result-b', name: '方案 B', badge: '构图优先', desc: '构图更舒展，适合做封面和横版海报。', score: '89%' },
    { id: 'result-c', name: '方案 C', badge: '氛围最佳', desc: '氛围光影更强，适合社交平台分享。', score: '90%' },
    { id: 'result-d', name: '方案 D', badge: '打印推荐', desc: '构图稳、留白足，适合打印与相册排版。', score: '88%' },
  ],
  creditPlans: [
    { id: 'credit-lite', name: '单次精修包', desc: '适合先验证成交链路，首期最容易卖。', points: '赠送 18 积分', deliverables: '1 张高清 + 基础精修 + 电子下载' },
    { id: 'credit-standard', name: '标准成交包', desc: '适合作为默认主推套餐，提高客单价。', points: '赠送 42 积分', deliverables: '4 张高清 + 排版海报 + 电子下载' },
    { id: 'credit-print', name: '打印加值包', desc: '用于验证打印转化与线下交付能力。', points: '赠送 66 积分', deliverables: '8 张高清 + 打印排版 + 相框优惠券' },
  ],
  subscriptionPlans: [
    { id: 'sub-month', name: '月度会员', desc: '适合高频用户，首期可以先卖这一档。', points: '每月返 120 积分', deliverables: '优先队列 + 模板抢先用 + 打印 95 折' },
    { id: 'sub-quarter', name: '季度会员', desc: '适合摄影工作室和内容创作者。', points: '每季返 420 积分', deliverables: '极速生成 + 专属客服 + 打印 9 折' },
  ],
  printOptions: [
    { id: 'digital-only', name: '仅电子交付', desc: '先拿电子版，适合低门槛成交。' },
    { id: 'print-basic', name: 'A4 精修打印', desc: '含 4 张精修打印与防水包装。' },
    { id: 'print-album', name: '轻相册礼盒', desc: '含 12P 相册排版与礼盒包装。' },
  ],
  paymentMethods: [
    { id: 'wechat_pay', name: '微信支付', provider: 'wechatpay', category: 'wallet', checkoutMode: 'redirect', desc: '适合中国大陆 H5 与小程序支付。' },
    { id: 'alipay', name: '支付宝', provider: 'alipay', category: 'wallet', checkoutMode: 'redirect', desc: '适合中国大陆网页与移动支付。' },
    { id: 'stripe_card', name: '银行卡', provider: 'stripe', category: 'card', checkoutMode: 'hosted', desc: '支持全球主要信用卡与借记卡。' },
    { id: 'paypal', name: 'PayPal', provider: 'paypal', category: 'wallet', checkoutMode: 'redirect', desc: '适合全球跨境数字商品支付。' },
    { id: 'apple_pay', name: 'Apple Pay', provider: 'stripe', category: 'wallet', checkoutMode: 'hosted', desc: '适合苹果设备上的快捷支付。' },
    { id: 'google_pay', name: 'Google Pay', provider: 'stripe', category: 'wallet', checkoutMode: 'hosted', desc: '适合安卓设备上的快捷支付。' },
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
  awaiting_payment: { label: '待支付', tone: 'slate', desc: '订单尚未支付完成，暂不进入履约。' },
  pending_review: { label: '待审核', tone: 'warning', desc: '已支付，等待确认素材、模板与打印需求。' },
  queued_for_print: { label: '待排产', tone: 'warning', desc: '订单已进入打印队列，等待排版与出片。' },
  printing: { label: '打印中', tone: 'accent', desc: '正在执行打印与后期出片。' },
  qc_review: { label: '质检中', tone: 'accent', desc: '正在校验成片、色彩、裁切与包装信息。' },
  ready_to_ship: { label: '待发货', tone: 'warning', desc: '质检通过，等待录入物流单号与交付。' },
  shipped: { label: '已发货', tone: 'accent', desc: '物流单已创建，正在运输途中。' },
  delivered: { label: '已签收', tone: 'success', desc: '纸质婚照或电子成片已交付完成。' },
  issue_hold: { label: '异常拦截', tone: 'danger', desc: '履约异常，需要人工介入处理。' },
  digital_preparing: { label: '电子交付处理中', tone: 'accent', desc: '正在准备高清电子成片与下载包。' },
  digital_ready: { label: '电子成片可下载', tone: 'success', desc: '高清电子成片已可下载。' },
  canceled: { label: '已取消', tone: 'danger', desc: '履约已取消。' },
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
    recipientName: extra.recipientName || '演示用户',
    recipientPhone: extra.recipientPhone || '+86 138 0000 0000',
    region: extra.region || (order.country === 'CN' ? '中国大陆' : 'Global'),
    city: extra.city || (order.country === 'CN' ? '上海' : 'Singapore'),
    addressLine1: extra.addressLine1 || (order.country === 'CN' ? '静安区示例路 88 号' : '1 Demo Street'),
    postalCode: extra.postalCode || (order.country === 'CN' ? '200040' : '048581'),
    slaText: extra.slaText || (deliveryType === 'digital' ? '预计 5 - 20 分钟交付电子成片' : '预计 2 - 5 个工作日完成打印与寄送'),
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
    ensureFulfillmentForOrder(latestPaidOrder, { note: '用户已提交打印申请，等待进入履约。' });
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
    throw new Error(payload?.message || '请求失败');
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
    tag: item.highlight_tag || (item.template_level === 'premium' ? '精选' : '推荐'),
    category: item.category_code || 'all',
    desc: item.description,
    fit: item.fit || '适合双人婚照生成',
    scene: item.scene || 'AI 场景合成',
    eta: item.eta_text || '3 分钟预览',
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
    throw new Error('对象存储上传失败');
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
    throw new Error('请选择图片文件');
  }

  const roleMap = { groom: 'groom_photo', bride: 'bride_photo' };
  const assetType = roleMap[role];
  if (!assetType) {
    throw new Error('未知素材角色');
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

async function createGenerationJob() {
  const state = getState();
  const template = getTemplateById(state.selectedTemplate);
  if (!template) {
    throw new Error('请先选择模板');
  }
  if (!state.groomAssetIds.length || !state.brideAssetIds.length) {
    throw new Error('请先完成双方素材上传');
  }

  const data = await request('/api/v1/generation-jobs', {
    method: 'POST',
    body: JSON.stringify({
      template_id: template.templateId,
      groom_asset_ids: state.groomAssetIds,
      bride_asset_ids: state.brideAssetIds,
      job_type: 'preview',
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
    generated: false,
    selectedResult: null,
    purchased: false,
    generationCount: state.generationCount + 1,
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












