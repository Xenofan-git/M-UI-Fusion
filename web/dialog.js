/* 面板自己的确认框和输入框，替代浏览器自带的 confirm / prompt 对话框
 *
 * 浏览器的对话框是系统样式（Chrome 里是一个黑色小窗），不跟随面板主题和语言，
 * 还会挡住整个页面的脚本。这里用和面板其他弹窗一样的 Liquid Glass 窗口：
 *
 *   if (!await muiConfirm(muiT('msg.confirmDeleteClient'), {danger: true})) return;
 *   const name = await muiPrompt(muiT('subtpl.renamePrompt'), currentName);  // 取消时为 null
 *
 * danger 用红色按钮，并且默认焦点在「取消」上，误按回车不会执行删除。
 * Esc 和点击遮罩都等于取消。
 */
(() => {
  const queue = [];
  let active = null;

  const button = (className, text) => {
    const element = document.createElement('button');
    element.type = 'button';
    element.className = className;
    element.textContent = text;
    return element;
  };

  // Keep native select semantics and optgroups, with a theme-matched
  // compact control whose width follows the selected label (not the
  // longest available option). Works on browsers without field-sizing.
  window.muiStyleChannelSelect = select => {
    if (!select) return;
    if (select.muiChannelSync) { select.muiChannelSync(); return; }
    const wrap = document.createElement('span');
    wrap.className = 'mui-channel-select' + (select.classList.contains('mui-dialog-input') ? ' mui-channel-select-dialog' : '');
    const sizer = document.createElement('span');
    sizer.className = 'mui-channel-sizer';
    sizer.setAttribute('aria-hidden','true');
    select.before(wrap);
    wrap.append(sizer,select);
    const sync = () => { sizer.textContent = select.selectedOptions[0]?.textContent || select.value || 'Direct'; };
    select.muiChannelSync = sync;
    select.addEventListener('change',sync);
    new MutationObserver(sync).observe(select,{childList:true,subtree:true,characterData:true,attributes:true,attributeFilter:['selected','label']});
    sync();
  };

  const show = ({title, message, description, input, confirmText, cancelText, danger, singleButton = false, success = false, error = false, autoCloseMs = 0}) => new Promise(resolve => {
    const job = () => {
      const backdrop = document.createElement('div');
      backdrop.className = 'modal-backdrop mui-dialog open';
      const panel = document.createElement('section');
      panel.className = 'modal-panel narrow mui-dialog-panel' + (singleButton ? ' mui-dialog-alert' : '');
      panel.setAttribute('role', input ? 'dialog' : 'alertdialog');
      panel.setAttribute('aria-modal', 'true');

      const header = document.createElement('header');
      header.className = 'modal-titlebar';
      header.textContent = title;
      header.id = 'mui-dialog-title-' + Date.now();
      panel.setAttribute('aria-labelledby', header.id);

      const content = document.createElement('div');
      content.className = 'modal-content mui-dialog-content';
      const text = document.createElement('p');
      text.className = 'mui-dialog-message';
      text.textContent = message;
      if (success || error) {
        const icon = document.createElement('span');
        icon.className = 'mui-dialog-status-icon' + (error ? ' mui-dialog-status-error' : '');
        icon.setAttribute('aria-hidden', 'true');
        icon.textContent = error ? '!' : '✓';
        content.appendChild(icon);
      }
      text.id = header.id + '-message';
      panel.setAttribute('aria-describedby', text.id);
      content.appendChild(text);
      if (description) {
        const hint=document.createElement('p');
        hint.className='mui-dialog-hint';
        hint.id=header.id+'-hint';
        hint.textContent=description;
        panel.setAttribute('aria-describedby',text.id+' '+hint.id);
        content.appendChild(hint);
      }
      let field = null;
      if (input) {
        field = document.createElement(input.groups ? 'select' : 'input');
        field.className = 'mui-dialog-input';
        if(input.groups){
          field.setAttribute('data-no-swift-picker','');
          for(const group of input.groups){
            const parent=group.label?document.createElement('optgroup'):field;
            if(group.label)parent.label=group.label;
            for(const entry of group.options||[]){
              const option=document.createElement('option');
              option.value=entry.value;option.textContent=entry.text;parent.appendChild(option);
            }
            if(parent!==field)field.appendChild(parent);
          }
        }
        field.value = input.value ?? '';
        field.spellcheck = false;
        field.setAttribute('aria-label', message);
        content.appendChild(field);
        if(input.groups)window.muiStyleChannelSelect(field);
      }

      const footer = document.createElement('footer');
      footer.className = 'modal-footer';
      const cancel = button('outline-btn', cancelText || muiT('common.cancel'));
      cancel.id = 'mui-dialog-cancel';
      const ok = button(danger ? 'danger-btn' : 'primary-btn', confirmText || muiT('common.confirm'));
      ok.id = 'mui-dialog-confirm';
      if (singleButton) footer.append(ok); else footer.append(cancel, ok);
      panel.append(header, content, footer);
      backdrop.appendChild(panel);

      const previousFocus = document.activeElement;
      let timer = null, finished = false;
      const finish = value => {
        if (finished) return;
        finished = true;
        if (timer !== null) clearTimeout(timer);
        document.removeEventListener('keydown', onKey, true);
        backdrop.remove();
        active = null;
        if (previousFocus && document.contains(previousFocus)) previousFocus.focus?.({preventScroll: true});
        resolve(value);
        const next = queue.shift();
        if (next) next();
      };
      const accept = () => finish(field ? field.value : true);
      const dismiss = () => finish(field ? null : false);
      const onKey = event => {
        if (event.key === 'Escape') { event.preventDefault(); event.stopPropagation(); dismiss(); }
        else if (event.key === 'Enter' && !event.isComposing && (event.target === field || event.target === ok)) { event.preventDefault(); event.stopPropagation(); accept(); }
        else if (event.key === 'Tab') {
          // Keep the focus inside the dialog.
          const stops = [field, singleButton ? null : cancel, ok].filter(Boolean);
          const index = stops.indexOf(document.activeElement);
          event.preventDefault();
          stops[(index + (event.shiftKey ? stops.length - 1 : 1)) % stops.length].focus();
        }
      };
      ok.onclick = accept;
      cancel.onclick = dismiss;
      backdrop.addEventListener('mousedown', event => { if (event.target === backdrop) dismiss(); });
      document.addEventListener('keydown', onKey, true);
      document.body.appendChild(backdrop);
      active = backdrop;
      if (singleButton && autoCloseMs > 0) timer = setTimeout(dismiss, autoCloseMs);
      requestAnimationFrame(() => {
        if (finished) return;
        if (field) { field.focus(); field.select?.(); }
        else (danger && !singleButton ? cancel : ok).focus();
      });
    };
    // One dialog at a time: a second request waits for the first answer.
    if (active) queue.push(job); else job();
  });

  window.muiConfirm = (message, options = {}) => show({
    title: options.title || muiT('dialog.confirmTitle'),
    message,
    confirmText: options.confirmText,
    cancelText: options.cancelText,
    danger: !!options.danger,
  });

  window.muiAlert = (message, options = {}) => show({
    title: options.title || muiT('dialog.confirmTitle'),
    message,
    confirmText: options.confirmText || muiT('common.close'),
    singleButton: true,
    success: !!options.success,
    error: !!options.error,
    autoCloseMs: options.autoCloseMs,
  });

  window.muiChoose = (message, groups, value, options = {}) => show({
    title: options.title || muiT('dialog.promptTitle'),
    message, description: options.description, input: {groups, value},
    confirmText: options.confirmText,
    danger: false,
  });

  window.muiPrompt = (message, value = '', options = {}) => show({
    title: options.title || muiT('dialog.promptTitle'),
    message,
    input: {value},
    confirmText: options.confirmText,
    danger: false,
  });
})();
