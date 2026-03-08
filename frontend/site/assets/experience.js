(function () {
  const localeCatalog = {
    'zh-Hans': { label: '简中', htmlLang: 'zh-CN', intl: 'zh-CN' },
    'zh-Hant': { label: '繁中', htmlLang: 'zh-HK', intl: 'zh-HK' },
    en: { label: 'English', htmlLang: 'en', intl: 'en-US' },
    ja: { label: '日本語', htmlLang: 'ja', intl: 'ja-JP' },
    ko: { label: '한국어', htmlLang: 'ko', intl: 'ko-KR' },
  };

  const themeCatalog = {
    system: {
      label: 'System',
      mode: 'auto',
    },
    light: {
      label: 'Aurora',
      mode: 'light',
      vars: {
        '--primary': '#111827',
        '--accent': '#7c3aed',
        '--accent-hover': '#6d28d9',
        '--success': '#10b981',
        '--warning': '#f59e0b',
        '--danger': '#ef4444',
        '--background': '#f8fafc',
        '--surface': '#ffffff',
        '--surface-muted': '#f1f5f9',
        '--surface-soft': '#eef2ff',
        '--border': '#e2e8f0',
        '--text': '#0f172a',
        '--text-body': '#334155',
        '--text-muted': '#64748b',
        '--body-bg': 'linear-gradient(180deg, #fcfcfd 0%, #f8fafc 100%)',
        '--nav-bg': 'rgba(252, 252, 253, 0.92)',
        '--nav-border-color': 'rgba(226, 232, 240, 0.92)',
        '--nav-hover-bg': 'rgba(255, 255, 255, 0.82)',
        '--button-secondary-bg': '#ffffff',
        '--button-ghost-bg': 'rgba(255, 255, 255, 0.72)',
        '--input-bg': '#ffffff',
        '--preview-bg': 'linear-gradient(180deg, #f8faff, #eef2ff)',
        '--toast-bg': '#111827',
        '--toast-text': '#ffffff',
      },
    },
    warm: {
      label: 'Champagne',
      mode: 'light',
      vars: {
        '--primary': '#22181c',
        '--accent': '#b45309',
        '--accent-hover': '#92400e',
        '--success': '#0f9f6e',
        '--warning': '#d97706',
        '--danger': '#dc2626',
        '--background': '#fdf8f3',
        '--surface': '#fffaf5',
        '--surface-muted': '#f6ede4',
        '--surface-soft': '#fff1df',
        '--border': '#ead9c8',
        '--text': '#2f241f',
        '--text-body': '#5d4b42',
        '--text-muted': '#8a7467',
        '--body-bg': 'linear-gradient(180deg, #fffaf6 0%, #fdf3ea 100%)',
        '--nav-bg': 'rgba(255, 250, 245, 0.92)',
        '--nav-border-color': 'rgba(234, 217, 200, 0.92)',
        '--nav-hover-bg': 'rgba(255, 255, 255, 0.76)',
        '--button-secondary-bg': '#fffaf5',
        '--button-ghost-bg': 'rgba(255, 250, 245, 0.82)',
        '--input-bg': '#fffdfb',
        '--preview-bg': 'linear-gradient(180deg, #fff7ef, #fdebd6)',
        '--toast-bg': '#3b2418',
        '--toast-text': '#fff9f5',
      },
    },
    dark: {
      label: 'Graphite',
      mode: 'dark',
      vars: {
        '--primary': '#e5e7eb',
        '--accent': '#8b5cf6',
        '--accent-hover': '#7c3aed',
        '--success': '#34d399',
        '--warning': '#fbbf24',
        '--danger': '#f87171',
        '--background': '#0b1220',
        '--surface': '#111827',
        '--surface-muted': '#162033',
        '--surface-soft': '#1a2440',
        '--border': '#243041',
        '--text': '#f8fafc',
        '--text-body': '#cbd5e1',
        '--text-muted': '#94a3b8',
        '--body-bg': 'linear-gradient(180deg, #08101d 0%, #0b1220 100%)',
        '--nav-bg': 'rgba(8, 16, 29, 0.86)',
        '--nav-border-color': 'rgba(36, 48, 65, 0.92)',
        '--nav-hover-bg': 'rgba(30, 41, 59, 0.78)',
        '--button-secondary-bg': '#162033',
        '--button-ghost-bg': 'rgba(22, 32, 51, 0.88)',
        '--input-bg': '#0f172a',
        '--preview-bg': 'linear-gradient(180deg, #172036, #0f172a)',
        '--toast-bg': '#f8fafc',
        '--toast-text': '#0f172a',
      },
    },
    midnight: {
      label: 'Midnight',
      mode: 'dark',
      vars: {
        '--primary': '#eef2ff',
        '--accent': '#38bdf8',
        '--accent-hover': '#0ea5e9',
        '--success': '#22c55e',
        '--warning': '#f59e0b',
        '--danger': '#fb7185',
        '--background': '#020617',
        '--surface': '#0f172a',
        '--surface-muted': '#101b32',
        '--surface-soft': '#13203d',
        '--border': '#20304c',
        '--text': '#e2e8f0',
        '--text-body': '#cbd5e1',
        '--text-muted': '#8da2c0',
        '--body-bg': 'radial-gradient(circle at top, #0f1f3a 0%, #020617 58%)',
        '--nav-bg': 'rgba(2, 6, 23, 0.86)',
        '--nav-border-color': 'rgba(32, 48, 76, 0.92)',
        '--nav-hover-bg': 'rgba(19, 32, 61, 0.78)',
        '--button-secondary-bg': '#101b32',
        '--button-ghost-bg': 'rgba(16, 27, 50, 0.88)',
        '--input-bg': '#09111f',
        '--preview-bg': 'linear-gradient(180deg, #10203b, #09111f)',
        '--toast-bg': '#e2e8f0',
        '--toast-text': '#0f172a',
      },
    },
  };

  const translations = {
    en: {
      '诺影婚照': 'Nuoying AI Wedding',
      '首页': 'Home',
      '试拍': 'Try',
      '模板': 'Templates',
      '工作台': 'Studio',
      '价格': 'Pricing',
      '我的': 'Account',
      '上传照片': 'Upload Photos',
      '上传夫妻照片': 'Upload Couple Photos',
      '选择模板': 'Choose Template',
      '选择婚照模板': 'Choose Wedding Templates',
      '生成工作台': 'Generation Studio',
      '开始生成': 'Generate Now',
      '开始生成预览': 'Generate Preview',
      '购买与打印': 'Purchase & Print',
      '我的订单与权益': 'Orders & Benefits',
      '订单详情': 'Order Details',
      '订单履约中心': 'Fulfillment Center',
      '对账视图': 'Reconciliation',
      'AI Provider 配置': 'AI Provider Config',
      '运营管理台': 'Ops Console',
      '支付处理中': 'Payment Processing',
      '支付完成': 'Payment Complete',
      '支付未完成': 'Payment Incomplete',
      '返回管理台': 'Back to Console',
      '保存配置': 'Save Config',
      '全局配置': 'Global Settings',
      '默认 Provider ID': 'Default Provider ID',
      '冷却秒数': 'Cooldown Seconds',
      '探测限制': 'Probe Limit',
      '运行状态': 'Runtime Status',
      '启用': 'Enabled',
      '停用': 'Disabled',
      'Provider 列表': 'Provider List',
      '配置建议': 'Configuration Tips',
      '新增 Provider': 'Add Provider',
      '模型映射': 'Model Mapping',
      'Key 池': 'Key Pool',
      '试用 Key': 'Trial Keys',
      '付费 Key': 'Paid Keys',
      '新增模型': 'Add Model',
      '新增试用 Key': 'Add Trial Key',
      '新增付费 Key': 'Add Paid Key',
      '删除 Provider': 'Remove Provider',
      '删除模型': 'Remove Model',
      '用途说明': 'Use Case',
      '回退别名': 'Fallback Alias',
      '队列层级（逗号分隔）': 'Queue Tiers (comma separated)',
      '附加 Header（JSON，可选）': 'Extra Headers (JSON, optional)',
      '模型白名单（逗号分隔，可选）': 'Model Allowlist (comma separated, optional)',
      '准备生成婚照预览...': 'Preparing wedding preview generation...',
      '点击按钮后，页面会调用后端创建任务并轮询状态。': 'Click the button to create a backend job and poll the status.',
      '素材准备完成': 'Assets Ready',
      '人物一致性分析': 'Identity Consistency Analysis',
      '场景与服饰合成': 'Scene & Outfit Composition',
      '婚照预览已完成': 'Preview Completed',
      '精修偏好': 'Retouch Preference',
      '当前工作台摘要': 'Studio Summary',
      '重新生成': 'Regenerate',
      '返回模板页': 'Back to Templates',
      '继续购买高清': 'Continue to HD Purchase',
      '选择你最满意的预览图': 'Choose Your Favorite Preview',
      '一致性评分': 'Consistency Score',
      '当前模板': 'Current Template',
      '任务编号': 'Job No.',
      '任务状态': 'Job Status',
      '任务进度': 'Progress',
      '已选结果': 'Selected Result',
      '未选择': 'Not Selected',
      '未创建': 'Not Created',
      '未开始': 'Not Started',
      '任务处理中': 'Processing...',
      '预览生成完成': 'Preview Completed',
      '婚照预览生成中': 'Generating Wedding Preview',
      '像本人优先': 'Natural Identity',
      '高级感优先': 'Premium Style',
      '打印构图优先': 'Print Composition',
      '面部更自然，不过度磨皮，适合首单转化。': 'Keeps faces natural and conversion-friendly.',
      '强调礼服层次、光影和封面感。': 'Emphasizes gown texture, lighting, and cover aesthetics.',
      '构图更稳，适合相册排版与摆台打印。': 'Stable composition for albums and prints.',
      '你还没有选择模板': 'You have not selected a template yet.',
      '建议先去模板页选择一个主力场景，再回来生成预览。': 'Choose a main template first, then come back to generate previews.',
      '去选模板': 'Choose Template',
      '还没有生成预览图': 'No preview has been generated yet.',
      '后端任务已完成，请选择结果图': 'The backend job is complete. Please choose a result.',
      '生成任务失败，请重试': 'Generation failed. Please try again.',
      '获取任务状态失败': 'Failed to fetch job status.',
      '请先选择模板': 'Please choose a template first.',
      '任务已创建：': 'Job created: ',
      '创建任务失败': 'Failed to create job.',
      '已重置当前结果，可重新生成': 'Current result has been reset. You can generate again.',
      '已恢复上次任务状态。': 'Previous job state restored.',
      '当前体验进度': 'Current Progress',
      '开始免费试拍': 'Start Free Trial',
      '先看模板': 'Browse Templates',
      '继续当前体验': 'Continue Session',
      '登录并签发 Token': 'Login & Issue Token',
      '同步当前用户': 'Sync Current User',
      '刷新会话': 'Refresh Session',
      '退出登录': 'Sign Out',
      '模拟下载高清': 'Mock HD Download',
      '模拟申请打印': 'Mock Print Request',
      '重置整套演示数据': 'Reset Demo Data',
      '创建订单并支付': 'Create Order & Pay',
      '返回工作台': 'Back to Studio',
      '订单摘要': 'Order Summary',
      '订单总额': 'Order Total',
      '交付': 'Delivery',
      '结算币种': 'Settlement Currency',
      '打印方案': 'Print Plan',
      '打印交付': 'Print Delivery',
      '当前套餐': 'Current Plan',
      '查看详情': 'View Details',
      '查看履约': 'View Fulfillment',
      '查看支付尝试': 'View Payment Attempts',
      '查看我的订单': 'View My Orders',
      '进入我的订单': 'Open My Orders',
      '继续生成新婚照': 'Create Another Wedding Set',
      '本地订单号': 'Local Order No.',
      '后端订单号': 'Backend Order No.',
      '打印选项': 'Print Options',
      '地区 / 币种': 'Region / Currency',
      '模板 / 结果': 'Template / Result',
      '订单状态': 'Order Status',
      '权益状态': 'Benefits Status',
      '履约状态': 'Fulfillment Status',
      '当前阶段': 'Current Stage',
      '高清下载次数': 'HD Download Count',
      '返回支付页': 'Back to Payment',
      '返回支付页重试': 'Return to Payment',
      '等待下一次轮询': 'Waiting for next polling round',
      '恢复超时': 'Recovery Timeout',
      '待支付': 'Pending Payment',
      '待审核': 'Pending Review',
      '待排产': 'Queued for Print',
      '打印中': 'Printing',
      '质检中': 'Quality Check',
      '待发货': 'Ready to Ship',
      '已发货': 'Shipped',
      '已签收': 'Delivered',
      '异常拦截': 'Issue Hold',
      '电子交付处理中': 'Preparing Digital Delivery',
      '电子成片可下载': 'Digital Files Ready',
      '已取消': 'Canceled',
      '语言': 'Language',
      '主题': 'Theme',
    },
    'zh-Hant': {
      '诺影婚照': '諾影婚照', '首页': '首頁', '试拍': '試拍', '模板': '模板', '工作台': '工作臺', '价格': '價格', '我的': '我的',
      '上传照片': '上傳照片', '上传夫妻照片': '上傳夫妻照片', '选择模板': '選擇模板', '选择婚照模板': '選擇婚照模板', '生成工作台': '生成工作臺',
      '开始生成': '開始生成', '开始生成预览': '開始生成預覽', '购买与打印': '購買與列印', '我的订单与权益': '我的訂單與權益', '订单详情': '訂單詳情', '订单履约中心': '履約中心',
      '对账视图': '對帳視圖', 'AI Provider 配置': 'AI Provider 配置', '运营管理台': '營運管理臺', '支付处理中': '支付處理中', '支付完成': '支付完成', '支付未完成': '支付未完成',
      '返回管理台': '返回管理臺', '保存配置': '儲存配置', '全局配置': '全域配置', '默认 Provider ID': '預設 Provider ID', '冷却秒数': '冷卻秒數', '探测限制': '探測限制',
      '运行状态': '運行狀態', '启用': '啟用', '停用': '停用', 'Provider 列表': 'Provider 列表', '配置建议': '配置建議', '新增 Provider': '新增 Provider', '模型映射': '模型映射',
      'Key 池': 'Key 池', '试用 Key': '試用 Key', '付费 Key': '付費 Key', '新增模型': '新增模型', '新增试用 Key': '新增試用 Key', '新增付费 Key': '新增付費 Key',
      '删除 Provider': '刪除 Provider', '删除模型': '刪除模型', '用途说明': '用途說明', '回退别名': '回退別名', '队列层级（逗号分隔）': '隊列層級（逗號分隔）',
      '附加 Header（JSON，可选）': '附加 Header（JSON，可選）', '模型白名单（逗号分隔，可选）': '模型白名單（逗號分隔，可選）',
      '准备生成婚照预览...': '準備生成婚照預覽...', '点击按钮后，页面会调用后端创建任务并轮询状态。': '點擊按鈕後，頁面會呼叫後端建立任務並輪詢狀態。',
      '素材准备完成': '素材準備完成', '人物一致性分析': '人物一致性分析', '场景与服饰合成': '場景與服飾合成', '婚照预览已完成': '婚照預覽已完成', '精修偏好': '精修偏好',
      '当前工作台摘要': '目前工作臺摘要', '重新生成': '重新生成', '返回模板页': '返回模板頁', '继续购买高清': '繼續購買高清', '选择你最满意的预览图': '選擇你最滿意的預覽圖',
      '一致性评分': '一致性評分', '当前模板': '目前模板', '任务编号': '任務編號', '任务状态': '任務狀態', '任务进度': '任務進度', '已选结果': '已選結果',
      '未选择': '未選擇', '未创建': '未建立', '未开始': '未開始', '任务处理中': '任務處理中', '预览生成完成': '預覽生成完成', '婚照预览生成中': '婚照預覽生成中',
      '像本人优先': '像本人優先', '高级感优先': '高級感優先', '打印构图优先': '列印構圖優先', '语言': '語言', '主题': '主題'
    },
    ja: {
      '诺影婚照': 'ノーイン ウェディング AI', '首页': 'ホーム', '试拍': 'お試し', '模板': 'テンプレート', '工作台': 'スタジオ', '价格': '料金', '我的': 'アカウント',
      '上传照片': '写真をアップロード', '上传夫妻照片': 'カップル写真をアップロード', '选择模板': 'テンプレート選択', '选择婚照模板': 'ウェディングテンプレートを選択', '生成工作台': '生成スタジオ',
      '开始生成': '生成開始', '开始生成预览': 'プレビュー生成', '购买与打印': '購入と印刷', '我的订单与权益': '注文と特典', '订单详情': '注文詳細', '订单履约中心': '履行センター',
      '对账视图': '照合ビュー', 'AI Provider 配置': 'AI Provider 設定', '运营管理台': '運営コンソール', '支付处理中': '決済処理中', '支付完成': '決済完了', '支付未完成': '決済未完了',
      '保存配置': '設定を保存', '全局配置': '全体設定', '默认 Provider ID': '既定 Provider ID', '冷却秒数': 'クールダウン秒数', '探测限制': 'プローブ上限', '运行状态': '稼働状態',
      '启用': '有効', '停用': '無効', 'Provider 列表': 'Provider 一覧', '配置建议': '設定のヒント', '新增 Provider': 'Provider を追加', '模型映射': 'モデルマッピング', 'Key 池': 'キー プール',
      '试用 Key': '試用キー', '付费 Key': '有料キー', '新增模型': 'モデルを追加', '准备生成婚照预览...': 'ウェディングプレビューを準備中...', '素材准备完成': '素材準備完了',
      '人物一致性分析': '人物整合性分析', '场景与服饰合成': 'シーンと衣装の合成', '婚照预览已完成': 'プレビュー完成', '精修偏好': 'レタッチ設定', '当前工作台摘要': 'スタジオ概要',
      '重新生成': '再生成', '返回模板页': 'テンプレートへ戻る', '继续购买高清': '高画質購入へ進む', '选择你最满意的预览图': 'お気に入りのプレビューを選択', '一致性评分': '整合性スコア',
      '当前模板': '現在のテンプレート', '任务编号': 'ジョブ番号', '任务状态': 'ジョブ状態', '任务进度': '進行状況', '已选结果': '選択済み結果', '未选择': '未選択', '未创建': '未作成', '未开始': '未開始',
      '任务处理中': '処理中', '预览生成完成': 'プレビュー生成完了', '婚照预览生成中': 'プレビュー生成中', '像本人优先': '本人らしさ優先', '高级感优先': '高級感優先', '打印构图优先': '印刷構図優先',
      '语言': '言語', '主题': 'テーマ'
    },
    ko: {
      '诺影婚照': '누오잉 웨딩 AI', '首页': '홈', '试拍': '체험', '模板': '템플릿', '工作台': '스튜디오', '价格': '요금', '我的': '내 정보',
      '上传照片': '사진 업로드', '上传夫妻照片': '커플 사진 업로드', '选择模板': '템플릿 선택', '选择婚照模板': '웨딩 템플릿 선택', '生成工作台': '생성 스튜디오',
      '开始生成': '생성 시작', '开始生成预览': '미리보기 생성', '购买与打印': '구매 및 인쇄', '我的订单与权益': '주문 및 혜택', '订单详情': '주문 상세', '订单履约中心': '이행 센터',
      '对账视图': '정산 보기', 'AI Provider 配置': 'AI Provider 설정', '运营管理台': '운영 콘솔', '支付处理中': '결제 처리 중', '支付完成': '결제 완료', '支付未完成': '결제 미완료',
      '保存配置': '설정 저장', '全局配置': '전역 설정', '默认 Provider ID': '기본 Provider ID', '冷却秒数': '쿨다운 초', '探测限制': '프로브 제한', '运行状态': '실행 상태', '启用': '활성', '停用': '비활성',
      'Provider 列表': 'Provider 목록', '配置建议': '설정 가이드', '新增 Provider': 'Provider 추가', '模型映射': '모델 매핑', 'Key 池': '키 풀', '试用 Key': '체험 키', '付费 Key': '유료 키',
      '新增模型': '모델 추가', '准备生成婚照预览...': '웨딩 미리보기를 준비 중...', '素材准备完成': '소재 준비 완료', '人物一致性分析': '인물 일관성 분석', '场景与服饰合成': '장면 및 의상 합성',
      '婚照预览已完成': '미리보기 완료', '精修偏好': '리터치 선호', '当前工作台摘要': '현재 스튜디오 요약', '重新生成': '다시 생성', '返回模板页': '템플릿으로 돌아가기', '继续购买高清': '고화질 구매 계속',
      '选择你最满意的预览图': '가장 마음에 드는 미리보기 선택', '一致性评分': '일관성 점수', '当前模板': '현재 템플릿', '任务编号': '작업 번호', '任务状态': '작업 상태', '任务进度': '진행률', '已选结果': '선택한 결과',
      '未选择': '선택 안 함', '未创建': '생성 안 됨', '未开始': '시작 안 함', '任务处理中': '처리 중', '预览生成完成': '미리보기 생성 완료', '婚照预览生成中': '웨딩 미리보기 생성 중', '像本人优先': '본인 느낌 우선', '高级感优先': '고급감 우선', '打印构图优先': '인쇄 구도 우선',
      '语言': '언어', '主题': '테마'
    }
  };

  const translationRules = {};
  const themeLabels = {
    system: { 'zh-Hans': '跟随系统', 'zh-Hant': '跟隨系統', en: 'System', ja: 'システム', ko: '시스템' },
    light: { 'zh-Hans': '晴光', 'zh-Hant': '晴光', en: 'Aurora', ja: 'オーロラ', ko: '오로라' },
    warm: { 'zh-Hans': '香槟金', 'zh-Hant': '香檳金', en: 'Champagne', ja: 'シャンパン', ko: '샴페인' },
    dark: { 'zh-Hans': '石墨', 'zh-Hant': '石墨', en: 'Graphite', ja: 'グラファイト', ko: '그래피트' },
    midnight: { 'zh-Hans': '子夜蓝', 'zh-Hant': '子夜藍', en: 'Midnight', ja: 'ミッドナイト', ko: '미드나잇' },
  };

  function rebuildTranslationRules() {
    Object.keys(translationRules).forEach((locale) => delete translationRules[locale]);
    Object.entries(translations).forEach(([locale, dict]) => {
      translationRules[locale] = Object.entries(dict).sort((a, b) => b[0].length - a[0].length);
    });
  }

  function registerTranslations(extraTranslations = {}) {
    Object.entries(extraTranslations).forEach(([locale, dict]) => {
      if (!translations[locale]) {
        translations[locale] = {};
      }
      Object.assign(translations[locale], dict || {});
    });
    rebuildTranslationRules();
    if (document.body) {
      applyLocale();
    }
  }

  function getThemeLabel(theme, locale = getLocale()) {
    return themeLabels[theme]?.[locale] || themeCatalog[theme]?.label || theme;
  }

  rebuildTranslationRules();

  const textNodeOriginals = new WeakMap();
  const attrOriginals = new WeakMap();
  let observer = null;
  let originalDocumentTitle = null;

  function getStoredLocale() {
    return getState().locale;
  }

  function detectBrowserLocale() {
    const languages = Array.isArray(navigator.languages) && navigator.languages.length
      ? navigator.languages
      : [navigator.language || navigator.userLanguage || 'zh-CN'];
    for (const item of languages) {
      const normalized = String(item || '').toLowerCase();
      if (!normalized) continue;
      if (normalized.startsWith('zh-hk') || normalized.startsWith('zh-mo') || normalized.startsWith('zh-tw') || normalized.includes('hant')) {
        return 'zh-Hant';
      }
      if (normalized.startsWith('zh')) {
        return 'zh-Hans';
      }
      if (normalized.startsWith('ja')) {
        return 'ja';
      }
      if (normalized.startsWith('ko')) {
        return 'ko';
      }
      if (normalized.startsWith('en')) {
        return 'en';
      }
    }
    return 'zh-Hans';
  }

  function getState() {
    try {
      return window.NuoyingSite?.getState?.() || {};
    } catch {
      return {};
    }
  }

  function patchState(next) {
    return window.NuoyingSite?.patchState?.(next) || next;
  }

  function getLocale() {
    return getStoredLocale() || detectBrowserLocale();
  }

  function getTheme() {
    return getState().theme || 'system';
  }

  function getIntlLocale(locale = getLocale()) {
    return localeCatalog[locale]?.intl || 'zh-CN';
  }

  function resolveTheme(theme = getTheme()) {
    if (theme !== 'system') {
      return themeCatalog[theme] ? theme : 'light';
    }
    const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
    return prefersDark ? 'dark' : 'light';
  }

  function translateText(text, locale = getLocale()) {
    if (!text || locale === 'zh-Hans') {
      return text;
    }
    const rules = translationRules[locale];
    if (!rules) {
      return text;
    }
    let output = String(text);
    rules.forEach(([source, target]) => {
      output = output.split(source).join(target);
    });
    return output;
  }

  function shouldSkipNode(node) {
    const parent = node.parentElement || node.parentNode;
    if (!parent || !parent.closest) return false;
    if (parent.closest('[data-no-translate="true"]')) return true;
    const tag = parent.tagName;
    return tag === 'SCRIPT' || tag === 'STYLE' || tag === 'TEXTAREA' || tag === 'CODE' || tag === 'PRE';
  }

  function translateTextNode(node) {
    if (!node || node.nodeType !== Node.TEXT_NODE || shouldSkipNode(node)) {
      return;
    }
    if (!textNodeOriginals.has(node)) {
      textNodeOriginals.set(node, node.nodeValue);
    }
    const original = textNodeOriginals.get(node);
    if (!original || !original.trim()) {
      return;
    }
    node.nodeValue = translateText(original);
  }

  function translateKey(key, locale = getLocale()) {
    if (key == null) return '';
    return translateText(String(key), locale);
  }

  function translateElementKeys(element) {
    if (!element || element.nodeType !== Node.ELEMENT_NODE) {
      return;
    }
    if (element.closest('[data-no-translate="true"]')) {
      return;
    }
    if (element.hasAttribute('data-i18n')) {
      element.textContent = translateKey(element.getAttribute('data-i18n'));
    }
    const keyedAttrs = [
      ['data-i18n-placeholder', 'placeholder'],
      ['data-i18n-title', 'title'],
      ['data-i18n-aria-label', 'aria-label'],
      ['data-i18n-alt', 'alt'],
    ];
    keyedAttrs.forEach(([keyAttr, targetAttr]) => {
      if (!element.hasAttribute(keyAttr)) return;
      element.setAttribute(targetAttr, translateKey(element.getAttribute(keyAttr)));
    });
  }

  function translateElementAttributes(element) {
    if (!element || element.nodeType !== Node.ELEMENT_NODE) {
      return;
    }
    if (element.closest('[data-no-translate="true"]')) {
      return;
    }
    const tracked = attrOriginals.get(element) || {};
    ['placeholder', 'title', 'aria-label'].forEach((attr) => {
      if (!element.hasAttribute(attr)) return;
      if (!tracked[attr]) {
        tracked[attr] = element.getAttribute(attr);
      }
      element.setAttribute(attr, translateText(tracked[attr]));
    });
    if (element.tagName === 'IMG' && element.hasAttribute('alt')) {
      if (!tracked.alt) {
        tracked.alt = element.getAttribute('alt');
      }
      element.setAttribute('alt', translateText(tracked.alt));
    }
    attrOriginals.set(element, tracked);
  }

  function translateSubtree(root) {
    if (!root) return;
    if (root.nodeType === Node.TEXT_NODE) {
      translateTextNode(root);
      return;
    }
    if (root.nodeType !== Node.ELEMENT_NODE && root !== document.body) {
      return;
    }
    if (root.nodeType === Node.ELEMENT_NODE) {
      translateElementKeys(root);
      translateElementAttributes(root);
    }
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT, null);
    let current = walker.currentNode;
    while (current) {
      if (current.nodeType === Node.TEXT_NODE) {
        translateTextNode(current);
      } else if (current.nodeType === Node.ELEMENT_NODE) {
        translateElementKeys(current);
        translateElementAttributes(current);
      }
      current = walker.nextNode();
    }
  }

  function applyLocale(locale = getLocale()) {
    const meta = localeCatalog[locale] || localeCatalog['zh-Hans'];
    document.documentElement.lang = meta.htmlLang;
    if (originalDocumentTitle == null) {
      originalDocumentTitle = document.title;
    }
    document.title = translateText(originalDocumentTitle, locale);
    translateSubtree(document.body);
    updateControlLabels();
  }

  function applyTheme(theme = getTheme()) {
    const resolved = resolveTheme(theme);
    const config = themeCatalog[resolved] || themeCatalog.light;
    const root = document.documentElement;
    root.setAttribute('data-theme', resolved);
    if (config.vars) {
      Object.entries(config.vars).forEach(([key, value]) => {
        root.style.setProperty(key, value);
      });
    }
    root.style.colorScheme = config.mode === 'dark' ? 'dark' : 'light';
    updateControlLabels();
  }

  function setLocale(locale) {
    const next = localeCatalog[locale] ? locale : 'zh-Hans';
    patchState({ locale: next });
    applyLocale(next);
  }

  function setTheme(theme) {
    const next = themeCatalog[theme] ? theme : 'system';
    patchState({ theme: next });
    applyTheme(next);
  }

  function injectControls() {
    const navInner = document.querySelector('.nav-inner');
    if (!navInner || document.getElementById('site-preferences')) {
      return;
    }
    const wrapper = document.createElement('div');
    wrapper.id = 'site-preferences';
    wrapper.className = 'site-preferences';
    wrapper.setAttribute('data-no-translate', 'true');
    wrapper.innerHTML = `
      <label class="pref-field">
        <span class="pref-label" id="locale-label">语言</span>
        <select class="pref-select" id="locale-switcher"></select>
      </label>
      <label class="pref-field">
        <span class="pref-label" id="theme-label">主题</span>
        <select class="pref-select" id="theme-switcher"></select>
      </label>
    `;
    navInner.appendChild(wrapper);

    const localeSelect = wrapper.querySelector('#locale-switcher');
    const themeSelect = wrapper.querySelector('#theme-switcher');
    renderPreferenceOptions(localeSelect, themeSelect);

    localeSelect.onchange = () => setLocale(localeSelect.value);
    themeSelect.onchange = () => setTheme(themeSelect.value);
  }

  function renderPreferenceOptions(localeSelect = document.getElementById('locale-switcher'), themeSelect = document.getElementById('theme-switcher')) {
    if (localeSelect) {
      const currentLocale = getLocale();
      localeSelect.innerHTML = Object.entries(localeCatalog)
        .map(([value, item]) => `<option value="${value}">${item.label}</option>`)
        .join('');
      localeSelect.value = currentLocale;
    }
    if (themeSelect) {
      const currentLocale = getLocale();
      const currentTheme = getTheme();
      themeSelect.innerHTML = Object.keys(themeCatalog)
        .map((value) => `<option value="${value}">${getThemeLabel(value, currentLocale)}</option>`)
        .join('');
      themeSelect.value = currentTheme;
    }
  }

  function updateControlLabels() {
    const localeLabel = document.getElementById('locale-label');
    const themeLabel = document.getElementById('theme-label');
    if (localeLabel) localeLabel.textContent = translateText('语言');
    if (themeLabel) themeLabel.textContent = translateText('主题');
    const localeSelect = document.getElementById('locale-switcher');
    const themeSelect = document.getElementById('theme-switcher');
    renderPreferenceOptions(localeSelect, themeSelect);
  }

  function observeDom() {
    if (observer || !document.body) {
      return;
    }
    observer = new MutationObserver((mutations) => {
      mutations.forEach((mutation) => {
        mutation.addedNodes.forEach((node) => translateSubtree(node));
        if (mutation.type === 'characterData') {
          translateTextNode(mutation.target);
        }
      });
    });
    observer.observe(document.body, { childList: true, subtree: true, characterData: true });
  }

  function init() {
    if (!getStoredLocale()) {
      patchState({ locale: detectBrowserLocale() });
    }
    injectControls();
    applyTheme();
    applyLocale();
    observeDom();
    if (window.matchMedia) {
      const media = window.matchMedia('(prefers-color-scheme: dark)');
      const handler = () => {
        if (getTheme() === 'system') {
          applyTheme('system');
        }
      };
      if (media.addEventListener) media.addEventListener('change', handler);
      else if (media.addListener) media.addListener(handler);
    }
  }

  window.NuoyingExperience = {
    getLocale,
    getTheme,
    getIntlLocale,
    setLocale,
    setTheme,
    applyLocale,
    applyTheme,
    translateText,
    registerTranslations,
    translateKey,
    detectBrowserLocale,
    refresh: () => applyLocale(),
  };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init, { once: true });
  } else {
    init();
  }
})();