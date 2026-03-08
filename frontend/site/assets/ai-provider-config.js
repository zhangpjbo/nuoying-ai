(() => {
  const {
    markActiveNav,
    consumeToast,
    toast,
    t,
    tf,
    getAIGatewayConfig,
    updateAIGatewayConfig,
    testAIGatewayProvider,
  } = window.NuoyingSite;

  markActiveNav('account');
  consumeToast();

  const providerListEl = document.getElementById('provider-list');
  const snapshotEl = document.getElementById('config-snapshot');
  const statusEl = document.getElementById('config-status');
  const dirtyChipEl = document.getElementById('config-dirty-chip');
  const defaultProviderInput = document.getElementById('default-provider');
  const cooldownInput = document.getElementById('cooldown-seconds');
  const probeLimitInput = document.getElementById('probe-limit');
  const runtimeEnabledSelect = document.getElementById('runtime-enabled');

  let runtimeConfig = null;
  let isDirty = false;
  let currentStatusMessage = '正在加载 AI Provider 配置...';
  let currentStatusTone = 'info';
  const collapsedProviders = new Set();

  function escapeHtml(value) {
    return String(value ?? '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function normalizeProviderId(value) {
    return String(value || '')
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9._/\s-]/g, '')
      .replace(/[._/\s-]+/g, '-')
      .replace(/^-+|-+$/g, '');
  }

  function safeParseJSON(text) {
    const raw = String(text || '').trim();
    if (!raw) return { ok: true, value: {} };
    try {
      const parsed = JSON.parse(raw);
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        return { ok: false, value: {}, error: 'Header JSON 必须是对象' };
      }
      return { ok: true, value: parsed };
    } catch {
      return { ok: false, value: {}, error: 'Header JSON 不是合法 JSON' };
    }
  }

  function toUniqueList(text) {
    const seen = new Set();
    return String(text || '')
      .split(',')
      .map((item) => item.trim())
      .filter((item) => item && !seen.has(item) && seen.add(item));
  }

  function defaultModel(alias, useCase, queueTiers, fallbackTo) {
    return {
      alias,
      model_name: '',
      use_case: useCase,
      queue_tiers: queueTiers,
      fallback_to: fallbackTo,
    };
  }

  function defaultProvider() {
    const timestamp = Date.now();
    return {
      id: `provider-${timestamp}`,
      name: 'New Provider',
      protocol: 'openai-compatible',
      base_url: '',
      api_key: '',
      headers: {},
      enabled: true,
      models: [
        defaultModel('preview', '预览图生成', ['trial', 'paid'], 'hd'),
        defaultModel('hd', '高清与打印图生成', ['paid'], 'preview'),
      ],
      trial_keys: [],
      paid_keys: [],
    };
  }

  function ensureConfigShape(config) {
    const next = config && typeof config === 'object' ? config : {};
    next.enabled = next.enabled !== false;
    next.default_provider = String(next.default_provider || '').trim();
    next.cooldown_seconds = Number(next.cooldown_seconds) > 0 ? Number(next.cooldown_seconds) : 30;
    next.probe_limit = Number(next.probe_limit) > 0 ? Number(next.probe_limit) : 1;
    next.providers = Array.isArray(next.providers) ? next.providers : [];

    next.providers = next.providers.map((provider, index) => ({
      id: String(provider?.id || provider?.name || `provider-${index + 1}`).trim(),
      name: String(provider?.name || provider?.id || `Provider ${index + 1}`).trim(),
      protocol: String(provider?.protocol || 'openai-compatible').trim() || 'openai-compatible',
      base_url: String(provider?.base_url || '').trim(),
      api_key: String(provider?.api_key || '').trim(),
      headers: provider?.headers && typeof provider.headers === 'object' && !Array.isArray(provider.headers) ? provider.headers : {},
      enabled: provider?.enabled !== false,
      models: Array.isArray(provider?.models)
        ? provider.models.map((model) => ({
            alias: String(model?.alias || '').trim(),
            model_name: String(model?.model_name || '').trim(),
            use_case: String(model?.use_case || '').trim(),
            queue_tiers: Array.isArray(model?.queue_tiers) ? model.queue_tiers.filter(Boolean) : [],
            fallback_to: String(model?.fallback_to || '').trim(),
          }))
        : [],
      trial_keys: Array.isArray(provider?.trial_keys)
        ? provider.trial_keys.map((item) => ({
            alias: String(item?.alias || '').trim(),
            api_key: String(item?.api_key || '').trim(),
            enabled: item?.enabled !== false,
            model_allowlist: Array.isArray(item?.model_allowlist) ? item.model_allowlist.filter(Boolean) : [],
            soft_concurrency_limit: Number(item?.soft_concurrency_limit) > 0 ? Number(item.soft_concurrency_limit) : 2,
          }))
        : [],
      paid_keys: Array.isArray(provider?.paid_keys)
        ? provider.paid_keys.map((item) => ({
            alias: String(item?.alias || '').trim(),
            api_key: String(item?.api_key || '').trim(),
            enabled: item?.enabled !== false,
            model_allowlist: Array.isArray(item?.model_allowlist) ? item.model_allowlist.filter(Boolean) : [],
            soft_concurrency_limit: Number(item?.soft_concurrency_limit) > 0 ? Number(item.soft_concurrency_limit) : 2,
          }))
        : [],
    }));

    return next;
  }

  function setDirty(next = true) {
    isDirty = !!next;
    if (!dirtyChipEl) return;
    dirtyChipEl.className = `status-chip ${isDirty ? 'warning' : 'slate'}`;
    dirtyChipEl.textContent = isDirty ? t('有未保存更改') : t('已同步');
  }

  function renderStatus(message, tone = 'info') {
    currentStatusMessage = message;
    currentStatusTone = tone;
    if (!statusEl) return;
    const styles = {
      info: 'border-color: rgba(124, 58, 237, 0.14); background: rgba(124, 58, 237, 0.06);',
      success: 'border-color: rgba(16, 185, 129, 0.18); background: rgba(16, 185, 129, 0.08);',
      warning: 'border-color: rgba(245, 158, 11, 0.18); background: rgba(245, 158, 11, 0.09);',
      error: 'border-color: rgba(239, 68, 68, 0.18); background: rgba(239, 68, 68, 0.08);',
    };
    statusEl.setAttribute('style', `margin-top: 16px; ${styles[tone] || styles.info}`);
    statusEl.textContent = t(message);
  }

  function fillGlobalFields() {
    if (!runtimeConfig) return;
    defaultProviderInput.value = runtimeConfig.default_provider || '';
    cooldownInput.value = runtimeConfig.cooldown_seconds || 30;
    probeLimitInput.value = runtimeConfig.probe_limit || 1;
    runtimeEnabledSelect.value = String(runtimeConfig.enabled !== false);
  }

  function renderSnapshot() {
    if (!snapshotEl || !runtimeConfig) return;
    const providers = Array.isArray(runtimeConfig.providers) ? runtimeConfig.providers : [];
    const enabledProviders = providers.filter((item) => item.enabled !== false).length;
    const modelCount = providers.reduce((count, item) => count + (item.models || []).length, 0);
    const keyCount = providers.reduce((count, item) => count + (item.trial_keys || []).length + (item.paid_keys || []).length, 0);
    snapshotEl.innerHTML = [
      [t('Provider 数量'), providers.length],
      [t('启用 Provider'), enabledProviders],
      [t('模型数量'), modelCount],
      [t('Key 数量'), keyCount],
      [t('默认 Provider'), runtimeConfig.default_provider || t('未设置')],
    ].map(([label, value]) => `<div class="summary-pair"><span>${escapeHtml(label)}</span><span>${escapeHtml(value)}</span></div>`).join('');
  }

  function syncFormIntoConfig() {
    if (!runtimeConfig) return;
    runtimeConfig.enabled = runtimeEnabledSelect.value !== 'false';
    runtimeConfig.default_provider = normalizeProviderId(defaultProviderInput.value);
    runtimeConfig.cooldown_seconds = Number(cooldownInput.value) > 0 ? Number(cooldownInput.value) : 30;
    runtimeConfig.probe_limit = Number(probeLimitInput.value) > 0 ? Number(probeLimitInput.value) : 1;

    document.querySelectorAll('[data-provider-index]').forEach((card) => {
      const providerIndex = Number(card.getAttribute('data-provider-index'));
      const provider = runtimeConfig.providers[providerIndex];
      if (!provider) return;

      provider.id = normalizeProviderId(card.querySelector('[data-field="id"]')?.value || provider.id);
      provider.name = String(card.querySelector('[data-field="name"]')?.value || provider.name || '').trim();
      provider.base_url = String(card.querySelector('[data-field="base_url"]')?.value || '').trim();
      provider.api_key = String(card.querySelector('[data-field="api_key"]')?.value || '').trim();
      provider.protocol = String(card.querySelector('[data-field="protocol"]')?.value || 'openai-compatible').trim() || 'openai-compatible';
      provider.enabled = (card.querySelector('[data-field="enabled"]')?.value || 'true') !== 'false';

      const parsedHeaders = safeParseJSON(card.querySelector('[data-field="headers"]')?.value || '');
      provider.headers = parsedHeaders.ok ? parsedHeaders.value : {};

      provider.models = Array.from(card.querySelectorAll('[data-model-index]')).map((row) => ({
        alias: String(row.querySelector('[data-model-field="alias"]')?.value || '').trim().toLowerCase(),
        model_name: String(row.querySelector('[data-model-field="model_name"]')?.value || '').trim(),
        use_case: String(row.querySelector('[data-model-field="use_case"]')?.value || '').trim(),
        queue_tiers: toUniqueList(row.querySelector('[data-model-field="queue_tiers"]')?.value || ''),
        fallback_to: String(row.querySelector('[data-model-field="fallback_to"]')?.value || '').trim(),
      }));

      ['trial_keys', 'paid_keys'].forEach((groupKey) => {
        provider[groupKey] = Array.from(card.querySelectorAll(`[data-key-group="${groupKey}"] [data-key-index]`)).map((row) => ({
          alias: String(row.querySelector('[data-key-field="alias"]')?.value || '').trim(),
          api_key: String(row.querySelector('[data-key-field="api_key"]')?.value || '').trim(),
          enabled: (row.querySelector('[data-key-field="enabled"]')?.value || 'true') !== 'false',
          model_allowlist: toUniqueList(row.querySelector('[data-key-field="model_allowlist"]')?.value || ''),
          soft_concurrency_limit: Number(row.querySelector('[data-key-field="soft_concurrency_limit"]')?.value) > 0
            ? Number(row.querySelector('[data-key-field="soft_concurrency_limit"]')?.value)
            : 2,
        }));
      });
    });
  }

  function clearInvalidState() {
    document.querySelectorAll('.is-invalid').forEach((element) => element.classList.remove('is-invalid'));
  }

  function markInvalid(selector, root = document) {
    const target = root?.querySelector?.(selector);
    if (target) target.classList.add('is-invalid');
  }

  function validateRuntimeConfig() {
    syncFormIntoConfig();
    clearInvalidState();

    const errors = [];
    const providers = Array.isArray(runtimeConfig?.providers) ? runtimeConfig.providers : [];
    if (!providers.length) {
      errors.push(t('至少需要一个 Provider'));
      return errors;
    }

    const providerIds = new Set();
    providers.forEach((provider, providerIndex) => {
      const card = providerListEl.querySelector(`[data-provider-index="${providerIndex}"]`);
      const providerLabel = provider.name || provider.id || tf('Provider #{index}', { index: providerIndex + 1 });

      if (!provider.id) {
        errors.push(tf('第 {index} 个 Provider 缺少可用的 Provider ID', { index: providerIndex + 1 }));
        markInvalid('[data-field="id"]', card);
      } else if (providerIds.has(provider.id)) {
        errors.push(tf('Provider ID 重复：{value}', { value: provider.id }));
        markInvalid('[data-field="id"]', card);
      } else {
        providerIds.add(provider.id);
      }

      if (!provider.base_url) {
        errors.push(tf('{provider} 缺少 Base URL', { provider: providerLabel }));
        markInvalid('[data-field="base_url"]', card);
      } else if (!/^https?:\/\//i.test(provider.base_url)) {
        errors.push(tf('{provider} 的 Base URL 必须以 http:// 或 https:// 开头', { provider: providerLabel }));
        markInvalid('[data-field="base_url"]', card);
      }

      const parsedHeaders = safeParseJSON(card?.querySelector('[data-field="headers"]')?.value || '');
      if (!parsedHeaders.ok) {
        errors.push(tf('{provider} 的 Header JSON 无效', { provider: providerLabel }));
        markInvalid('[data-field="headers"]', card);
      }

      if (!provider.models.length) {
        errors.push(tf('{provider} 至少需要一个模型映射', { provider: providerLabel }));
      } else {
        const modelAliases = new Set();
        provider.models.forEach((model, modelIndex) => {
          const row = card?.querySelector(`[data-model-index="${modelIndex}"]`);
          if (!model.alias || !model.model_name) {
            errors.push(tf('{provider} 的第 {index} 个模型缺少 alias 或 model name', { provider: providerLabel, index: modelIndex + 1 }));
            if (!model.alias) markInvalid('[data-model-field="alias"]', row);
            if (!model.model_name) markInvalid('[data-model-field="model_name"]', row);
          } else if (modelAliases.has(model.alias)) {
            errors.push(tf('{provider} 存在重复的模型 alias：{value}', { provider: providerLabel, value: model.alias }));
            markInvalid('[data-model-field="alias"]', row);
          } else {
            modelAliases.add(model.alias);
          }
        });
      }

      ['trial_keys', 'paid_keys'].forEach((groupKey) => {
        const keyAliases = new Set();
        (provider[groupKey] || []).forEach((item, keyIndex) => {
          const row = card?.querySelector(`[data-key-group="${groupKey}"] [data-key-index="${keyIndex}"]`);
          if (!item.alias) {
            errors.push(tf('{provider} 的第 {index} 个 Key 缺少 alias', { provider: providerLabel, index: keyIndex + 1 }));
            markInvalid('[data-key-field="alias"]', row);
          } else if (keyAliases.has(item.alias)) {
            errors.push(tf('{provider} 存在重复的 Key alias：{value}', { provider: providerLabel, value: item.alias }));
            markInvalid('[data-key-field="alias"]', row);
          } else {
            keyAliases.add(item.alias);
          }
          if (Number(item.soft_concurrency_limit) <= 0) {
            errors.push(tf('{provider} 的 Key {value} 并发限制必须大于 0', { provider: providerLabel, value: item.alias || `#${keyIndex + 1}` }));
            markInvalid('[data-key-field="soft_concurrency_limit"]', row);
          }
        });
      });
    });

    if (runtimeConfig.default_provider && !providerIds.has(runtimeConfig.default_provider)) {
      errors.push(tf('默认 Provider 不存在：{value}', { value: runtimeConfig.default_provider }));
      defaultProviderInput.classList.add('is-invalid');
    }

    return errors;
  }

  function validateProviderForTest(provider, card, mode, modelAlias) {
    clearInvalidState();
    const providerLabel = provider.name || provider.id || t('未命名 Provider');
    const errors = [];
    if (!provider.id) {
      errors.push(t('请先补齐 Provider ID'));
      markInvalid('[data-field="id"]', card);
    }
    if (!provider.base_url) {
      errors.push(tf('{provider} 缺少 Base URL', { provider: providerLabel }));
      markInvalid('[data-field="base_url"]', card);
    } else if (!/^https?:\/\//i.test(provider.base_url)) {
      errors.push(tf('{provider} 的 Base URL 必须以 http:// 或 https:// 开头', { provider: providerLabel }));
      markInvalid('[data-field="base_url"]', card);
    }
    const parsedHeaders = safeParseJSON(card?.querySelector('[data-field="headers"]')?.value || '');
    if (!parsedHeaders.ok) {
      errors.push(tf('{provider} 的 Header JSON 无效', { provider: providerLabel }));
      markInvalid('[data-field="headers"]', card);
    }
    if ((mode === 'chat' || mode === 'images')) {
      const aliases = new Set((provider.models || []).map((item) => item.alias).filter(Boolean));
      if (!aliases.size) {
        errors.push(tf('{provider} 至少需要一个模型映射', { provider: providerLabel }));
      } else if (!modelAlias || !aliases.has(String(modelAlias).trim().toLowerCase())) {
        errors.push(tf('{provider} 需要一个可用的模型 alias 用于测试', { provider: providerLabel }));
        markInvalid('[data-test-field="model_alias"]', card);
      }
    }
    return errors;
  }

  function testModeOptions(selected) {
    return [
      ['models', t('测试模型列表')],
      ['chat', t('测试聊天接口')],
      ['images', t('测试图片接口')],
    ].map(([value, label]) => `<option value="${value}" ${selected === value ? 'selected' : ''}>${escapeHtml(label)}</option>`).join('');
  }

  function keyItemTemplate(providerIndex, groupKey, key, keyIndex) {
    return `
      <div class="queue-item" data-key-index="${keyIndex}">
        <div class="toolbar-row">
          <strong>${escapeHtml(key.alias || `${groupKey}-${keyIndex + 1}`)}</strong>
          <button class="btn btn-ghost" type="button" data-remove-key="${providerIndex}:${groupKey}:${keyIndex}">${t('删除')}</button>
        </div>
        <div class="form-grid provider-form-grid compact-form" style="margin-top: 12px;">
          <label class="field-block">
            <span class="field-label">${t('Key 别名')}</span>
            <input class="input-control" data-key-field="alias" type="text" value="${escapeHtml(key.alias || '')}" />
          </label>
          <label class="field-block">
            <span class="field-label">API Key</span>
            <input class="input-control" data-key-field="api_key" type="text" value="${escapeHtml(key.api_key || '')}" />
          </label>
          <label class="field-block">
            <span class="field-label">${t('模型白名单')}</span>
            <input class="input-control" data-key-field="model_allowlist" type="text" value="${escapeHtml((key.model_allowlist || []).join(', '))}" placeholder="preview, hd" />
          </label>
          <label class="field-block">
            <span class="field-label">${t('软并发限制')}</span>
            <input class="input-control" data-key-field="soft_concurrency_limit" type="number" min="1" step="1" value="${escapeHtml(key.soft_concurrency_limit || 2)}" />
          </label>
          <label class="field-block provider-form-span-2">
            <span class="field-label">${t('启用 Key')}</span>
            <select class="select-control" data-key-field="enabled">
              <option value="true" ${key.enabled !== false ? 'selected' : ''}>${t('启用')}</option>
              <option value="false" ${key.enabled === false ? 'selected' : ''}>${t('停用')}</option>
            </select>
          </label>
        </div>
      </div>
    `;
  }

  function modelItemTemplate(providerIndex, model, modelIndex) {
    return `
      <div class="queue-item" data-model-index="${modelIndex}">
        <div class="toolbar-row">
          <strong>${escapeHtml(model.alias || `${t('模型')} ${modelIndex + 1}`)}</strong>
          <button class="btn btn-ghost" type="button" data-remove-model="${providerIndex}:${modelIndex}">${t('删除')}</button>
        </div>
        <div class="form-grid provider-form-grid compact-form" style="margin-top: 12px;">
          <label class="field-block">
            <span class="field-label">Alias</span>
            <input class="input-control" data-model-field="alias" type="text" value="${escapeHtml(model.alias || '')}" placeholder="preview" />
          </label>
          <label class="field-block">
            <span class="field-label">${t('模型名')}</span>
            <input class="input-control" data-model-field="model_name" type="text" value="${escapeHtml(model.model_name || '')}" placeholder="gpt-image-1" />
          </label>
          <label class="field-block">
            <span class="field-label">${t('用途说明')}</span>
            <input class="input-control" data-model-field="use_case" type="text" value="${escapeHtml(model.use_case || '')}" placeholder="${escapeHtml(t('例如预览图生成'))}" />
          </label>
          <label class="field-block">
            <span class="field-label">${t('可用队列')}</span>
            <input class="input-control" data-model-field="queue_tiers" type="text" value="${escapeHtml((model.queue_tiers || []).join(', '))}" placeholder="trial, paid" />
          </label>
          <label class="field-block provider-form-span-2">
            <span class="field-label">${t('回退 Alias')}</span>
            <input class="input-control" data-model-field="fallback_to" type="text" value="${escapeHtml(model.fallback_to || '')}" placeholder="hd" />
          </label>
        </div>
      </div>
    `;
  }

  function providerCardTemplate(provider, index) {
    const isCollapsed = collapsedProviders.has(index);
    const models = Array.isArray(provider.models) ? provider.models : [];
    const trialKeys = Array.isArray(provider.trial_keys) ? provider.trial_keys : [];
    const paidKeys = Array.isArray(provider.paid_keys) ? provider.paid_keys : [];
    return `
      <div class="timeline-card provider-card" data-provider-index="${index}">
        <div class="queue-head">
          <div>
            <strong>${escapeHtml(provider.name || provider.id || tf('Provider #{index}', { index: index + 1 }))}</strong>
            <div class="muted" style="margin-top: 6px;">${escapeHtml(provider.id || t('未设置'))} · ${escapeHtml(provider.protocol || 'openai-compatible')}</div>
          </div>
          <div class="page-actions provider-card-actions" style="margin-top: 0;">
            <span class="status-chip ${provider.enabled !== false ? 'success' : 'slate'}">${provider.enabled !== false ? t('启用中') : t('已停用')}</span>
            <button class="btn btn-ghost" type="button" data-set-default-provider="${index}">${t('设为默认')}</button>
            <button class="btn btn-ghost" type="button" data-toggle-provider="${index}">${isCollapsed ? t('展开') : t('收起')}</button>
            <button class="btn btn-secondary" type="button" data-remove-provider="${index}">${t('删除 Provider')}</button>
          </div>
        </div>
        <div class="provider-body ${isCollapsed ? 'provider-body-collapsed' : ''}">
          <div class="form-grid provider-form-grid" style="margin-top: 14px;">
            <label class="field-block">
              <span class="field-label">Provider ID</span>
              <input class="input-control" data-field="id" type="text" value="${escapeHtml(provider.id || '')}" placeholder="openai-main" />
            </label>
            <label class="field-block">
              <span class="field-label">${t('显示名称')}</span>
              <input class="input-control" data-field="name" type="text" value="${escapeHtml(provider.name || '')}" />
            </label>
            <label class="field-block provider-form-span-2">
              <span class="field-label">Base URL</span>
              <input class="input-control" data-field="base_url" type="text" value="${escapeHtml(provider.base_url || '')}" placeholder="https://api.openai.com/v1" />
            </label>
            <label class="field-block provider-form-span-2">
              <span class="field-label">API Key</span>
              <input class="input-control" data-field="api_key" type="text" value="${escapeHtml(provider.api_key || '')}" placeholder="sk-..." />
            </label>
            <label class="field-block">
              <span class="field-label">Protocol</span>
              <input class="input-control" data-field="protocol" type="text" value="${escapeHtml(provider.protocol || 'openai-compatible')}" />
            </label>
            <label class="field-block">
              <span class="field-label">${t('Provider 启用')}</span>
              <select class="select-control" data-field="enabled">
                <option value="true" ${provider.enabled !== false ? 'selected' : ''}>${t('启用')}</option>
                <option value="false" ${provider.enabled === false ? 'selected' : ''}>${t('停用')}</option>
              </select>
            </label>
            <label class="field-block provider-form-span-2">
              <span class="field-label">Headers JSON</span>
              <textarea class="textarea-control" data-field="headers" placeholder='{"x-api-key":"demo"}'>${escapeHtml(JSON.stringify(provider.headers || {}, null, 2))}</textarea>
            </label>
          </div>

          <div class="provider-split" style="display:grid;gap:14px;grid-template-columns:1fr 1fr;margin-top:16px;">
            <div class="queue-item">
              <div class="queue-head">
                <strong>${t('模型映射')}</strong>
                <button class="btn btn-ghost" type="button" data-add-model="${index}">${t('新增模型')}</button>
              </div>
              <div class="timeline-list" style="margin-top: 12px;">
                ${models.map((model, modelIndex) => modelItemTemplate(index, model, modelIndex)).join('') || `<div class="empty-card"><strong>${t('暂无模型')}</strong><div class="muted">${t('至少配置一个模型 alias 和真实 model name。')}</div></div>`}
              </div>
            </div>

            <div class="queue-item">
              <div class="queue-head">
                <strong>${t('联调测试')}</strong>
                <span class="status-chip accent">${t('无需先保存')}</span>
              </div>
              <div class="form-grid provider-form-grid compact-form" style="margin-top: 12px;">
                <label class="field-block">
                  <span class="field-label">${t('测试模式')}</span>
                  <select class="select-control" data-test-field="mode">${testModeOptions('models')}</select>
                </label>
                <label class="field-block">
                  <span class="field-label">${t('模型 Alias')}</span>
                  <input class="input-control" data-test-field="model_alias" type="text" value="${escapeHtml(models[0]?.alias || '')}" placeholder="preview" />
                </label>
                <label class="field-block provider-form-span-2">
                  <span class="field-label">Prompt</span>
                  <textarea class="textarea-control" data-test-field="prompt" placeholder="${escapeHtml(t('输入测试 Prompt，用于 chat 或 images 模式。'))}">${escapeHtml(t('Reply with a short OK for connectivity verification.'))}</textarea>
                </label>
              </div>
              <div class="page-actions" style="margin-top: 12px;">
                <button class="btn btn-secondary" type="button" data-test-provider="${index}">${t('测试 Provider')}</button>
              </div>
            </div>
          </div>

          <div class="provider-split" style="display:grid;gap:14px;grid-template-columns:1fr 1fr;margin-top:16px;">
            <div class="queue-item" data-key-group="trial_keys">
              <div class="queue-head">
                <strong>${t('试用 Key')}</strong>
                <button class="btn btn-ghost" type="button" data-add-key="${index}:trial_keys">${t('新增试用 Key')}</button>
              </div>
              <div class="timeline-list" style="margin-top: 12px;">
                ${trialKeys.map((item, keyIndex) => keyItemTemplate(index, 'trial_keys', item, keyIndex)).join('') || `<div class="empty-card"><strong>${t('暂无试用 Key')}</strong><div class="muted">${t('可按 alias 区分试用池并限制模型白名单。')}</div></div>`}
              </div>
            </div>
            <div class="queue-item" data-key-group="paid_keys">
              <div class="queue-head">
                <strong>${t('付费 Key')}</strong>
                <button class="btn btn-ghost" type="button" data-add-key="${index}:paid_keys">${t('新增付费 Key')}</button>
              </div>
              <div class="timeline-list" style="margin-top: 12px;">
                ${paidKeys.map((item, keyIndex) => keyItemTemplate(index, 'paid_keys', item, keyIndex)).join('') || `<div class="empty-card"><strong>${t('暂无付费 Key')}</strong><div class="muted">${t('建议把高并发或高成本模型放在付费池里调度。')}</div></div>`}
              </div>
            </div>
          </div>
        </div>
      </div>
    `;
  }

  function renderProviders() {
    if (!providerListEl || !runtimeConfig) return;
    const providers = Array.isArray(runtimeConfig.providers) ? runtimeConfig.providers : [];
    if (!providers.length) {
      providerListEl.innerHTML = `
        <div class="empty-card">
          <strong>${t('还没有 Provider')}</strong>
          <div class="muted">${t('点击“新增 Provider”即可开始配置任何兼容 OpenAI 请求的平台。')}</div>
        </div>
      `;
      bindEvents();
      return;
    }
    providerListEl.innerHTML = providers.map((provider, index) => providerCardTemplate(provider, index)).join('');
    bindEvents();
  }

  function bindGlobalFieldEvents() {
    [defaultProviderInput, cooldownInput, probeLimitInput, runtimeEnabledSelect].forEach((element) => {
      if (!element) return;
      element.addEventListener('input', () => {
        syncFormIntoConfig();
        setDirty(true);
        renderSnapshot();
      });
      element.addEventListener('change', () => {
        syncFormIntoConfig();
        setDirty(true);
        renderSnapshot();
      });
    });
  }

  function bindEvents() {
    document.querySelectorAll('input[data-field], textarea[data-field], select[data-field], input[data-model-field], textarea[data-model-field], select[data-model-field], input[data-key-field], textarea[data-key-field], select[data-key-field], input[data-test-field], textarea[data-test-field], select[data-test-field]').forEach((element) => {
      element.oninput = () => {
        syncFormIntoConfig();
        setDirty(true);
        renderSnapshot();
      };
      element.onchange = () => {
        syncFormIntoConfig();
        setDirty(true);
        renderSnapshot();
      };
    });

    document.querySelectorAll('[data-toggle-provider]').forEach((button) => {
      button.onclick = () => {
        const index = Number(button.dataset.toggleProvider);
        if (collapsedProviders.has(index)) collapsedProviders.delete(index);
        else collapsedProviders.add(index);
        renderProviders();
      };
    });

    document.querySelectorAll('[data-set-default-provider]').forEach((button) => {
      button.onclick = () => {
        syncFormIntoConfig();
        const provider = runtimeConfig?.providers?.[Number(button.dataset.setDefaultProvider)];
        if (!provider) return;
        runtimeConfig.default_provider = provider.id;
        provider.enabled = true;
        defaultProviderInput.value = provider.id;
        setDirty(true);
        renderProviders();
        renderSnapshot();
        renderStatus(tf('已切换默认 Provider：{value}', { value: provider.name || provider.id }), 'success');
      };
    });

    document.querySelectorAll('[data-remove-provider]').forEach((button) => {
      button.onclick = () => {
        const index = Number(button.dataset.removeProvider);
        if (!Number.isFinite(index)) return;
        runtimeConfig.providers.splice(index, 1);
        if (runtimeConfig.default_provider && !runtimeConfig.providers.some((item) => item.id === runtimeConfig.default_provider)) {
          runtimeConfig.default_provider = runtimeConfig.providers[0]?.id || '';
          defaultProviderInput.value = runtimeConfig.default_provider;
        }
        setDirty(true);
        renderProviders();
        renderSnapshot();
      };
    });

    document.querySelectorAll('[data-add-model]').forEach((button) => {
      button.onclick = () => {
        const provider = runtimeConfig?.providers?.[Number(button.dataset.addModel)];
        if (!provider) return;
        provider.models.push(defaultModel('', '', ['trial', 'paid'], ''));
        setDirty(true);
        renderProviders();
        renderSnapshot();
      };
    });

    document.querySelectorAll('[data-remove-model]').forEach((button) => {
      button.onclick = () => {
        const [providerIndex, modelIndex] = button.dataset.removeModel.split(':').map(Number);
        const provider = runtimeConfig?.providers?.[providerIndex];
        if (!provider) return;
        provider.models.splice(modelIndex, 1);
        setDirty(true);
        renderProviders();
        renderSnapshot();
      };
    });

    document.querySelectorAll('[data-add-key]').forEach((button) => {
      button.onclick = () => {
        const [providerIndex, groupKey] = button.dataset.addKey.split(':');
        const provider = runtimeConfig?.providers?.[Number(providerIndex)];
        if (!provider) return;
        provider[groupKey].push({
          alias: `${groupKey === 'trial_keys' ? 'trial' : 'paid'}-${Date.now()}`,
          api_key: '',
          enabled: true,
          model_allowlist: [],
          soft_concurrency_limit: 2,
        });
        setDirty(true);
        renderProviders();
        renderSnapshot();
      };
    });

    document.querySelectorAll('[data-remove-key]').forEach((button) => {
      button.onclick = () => {
        const [providerIndex, groupKey, keyIndex] = button.dataset.removeKey.split(':');
        const provider = runtimeConfig?.providers?.[Number(providerIndex)];
        if (!provider || !provider[groupKey]) return;
        provider[groupKey].splice(Number(keyIndex), 1);
        setDirty(true);
        renderProviders();
        renderSnapshot();
      };
    });

    document.querySelectorAll('[data-test-provider]').forEach((button) => {
      button.onclick = async () => {
        syncFormIntoConfig();
        const providerIndex = Number(button.dataset.testProvider);
        const provider = runtimeConfig?.providers?.[providerIndex];
        const card = providerListEl.querySelector(`[data-provider-index="${providerIndex}"]`);
        if (!provider || !card) return;

        const mode = card.querySelector('[data-test-field="mode"]')?.value || 'models';
        const modelAlias = String(card.querySelector('[data-test-field="model_alias"]')?.value || '').trim().toLowerCase();
        const prompt = card.querySelector('[data-test-field="prompt"]')?.value || '';
        const errors = validateProviderForTest(provider, card, mode, modelAlias);
        if (errors.length) {
          renderStatus(errors[0], 'warning');
          toast(errors[0]);
          return;
        }

        button.disabled = true;
        renderStatus(tf('正在测试 {provider} / {mode} ...', { provider: provider.name || provider.id, mode }), 'info');
        try {
          const result = await testAIGatewayProvider({
            provider_id: provider.id,
            provider,
            model_alias: modelAlias,
            prompt,
            test_mode: mode,
          });
          if (result.ok) {
            renderStatus(tf('{provider} 测试通过：{message}', { provider: provider.name || provider.id, message: result.message }), 'success');
            toast(tf('Provider 测试通过：{status}', { status: result.status_code || '200' }));
          } else {
            renderStatus(tf('{provider} 测试失败：{message}', { provider: provider.name || provider.id, message: result.message || 'unknown error' }), 'error');
            toast(tf('Provider 测试失败：{status}', { status: result.status_code || 'network' }));
          }
        } catch (error) {
          renderStatus(error.message || t('Provider 测试失败，请检查 Base URL / API Key / headers。'), 'error');
          toast(error.message || t('Provider 测试失败'));
        } finally {
          button.disabled = false;
        }
      };
    });
  }

  function rerenderForLocale() {
    syncFormIntoConfig();
    fillGlobalFields();
    renderProviders();
    renderSnapshot();
    setDirty(isDirty);
    renderStatus(currentStatusMessage, currentStatusTone);
  }

  async function loadConfig() {
    try {
      runtimeConfig = ensureConfigShape(await getAIGatewayConfig());
      fillGlobalFields();
      renderProviders();
      renderSnapshot();
      setDirty(false);
      renderStatus('已加载 AI Provider 配置，你现在可以直接调整并测试。', 'info');
    } catch (error) {
      renderStatus(error.message || '加载 AI Provider 配置失败，请确认管理员身份与后端接口。', 'error');
      toast(error.message || 'Load config failed');
    }
  }

  document.getElementById('add-provider-btn').onclick = () => {
    if (!runtimeConfig) {
      runtimeConfig = ensureConfigShape({ enabled: true, default_provider: '', cooldown_seconds: 30, probe_limit: 1, providers: [] });
    }
    const provider = defaultProvider();
    runtimeConfig.providers.push(provider);
    if (!runtimeConfig.default_provider) {
      runtimeConfig.default_provider = provider.id;
      defaultProviderInput.value = provider.id;
    }
    setDirty(true);
    renderProviders();
    renderSnapshot();
    renderStatus('已新增 Provider，请继续填写 Base URL、模型与 Key 配置。', 'info');
  };

  document.getElementById('expand-all-providers-btn').onclick = () => {
    collapsedProviders.clear();
    renderProviders();
  };

  document.getElementById('collapse-all-providers-btn').onclick = () => {
    (runtimeConfig?.providers || []).forEach((_, index) => collapsedProviders.add(index));
    renderProviders();
  };

  document.getElementById('save-config-btn').onclick = async () => {
    if (!runtimeConfig) {
      toast('当前没有可保存的配置');
      return;
    }
    const errors = validateRuntimeConfig();
    if (errors.length) {
      renderStatus(errors[0], 'warning');
      toast(errors[0]);
      return;
    }
    try {
      const result = await updateAIGatewayConfig(runtimeConfig);
      runtimeConfig = ensureConfigShape(result);
      fillGlobalFields();
      renderProviders();
      renderSnapshot();
      setDirty(false);
      renderStatus('已保存 AI Gateway 配置，新的 Provider 编排已生效。', 'success');
      toast('AI provider config saved');
    } catch (error) {
      renderStatus(error.message || '保存配置失败，请检查接口返回信息。', 'error');
      toast(error.message || 'Save config failed');
    }
  };

  document.addEventListener('change', (event) => {
    if (event.target?.id === 'locale-switcher') {
      setTimeout(rerenderForLocale, 0);
    }
  });

  window.addEventListener('beforeunload', (event) => {
    if (!isDirty) return;
    event.preventDefault();
    event.returnValue = '';
  });

  bindGlobalFieldEvents();
  loadConfig();
})();
