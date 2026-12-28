(() => {
  "use strict";
  const el = id => document.getElementById("tproxy-" + id);
  const ru = () => (window.muiGetAppliedLang?.() || window.muiGetLang?.() || "ru") === "ru";
  const tr = (r, e) => ru() ? r : e;
  const currentWAN="@MUI-TPROXY-CURRENT-WAN";
  let view = null, busy = false, loadFailed = false, chosen = new Set(), loadedNetwork = null, networkChoices = [], individualRoutes = [], hadIndividualRoutes = false, openIndividualPicker = null;
  let wanPollPending = false;
  function renderCurrentWAN() {
    const row=el("current-wan-row"), value=el("current-wan-value");
    if(!row||!value)return;
    el("current-wan-label").textContent=tr("Текущий исходящий интерфейс:","Current outgoing interface:");
    const current=view?.currentWAN;
    const label=current?.status==="selected"&&current.interface?current.interface:
      current?.status==="disabled"?tr("TProxy выключен","TProxy disabled"):
      current?.status==="unmapped"?tr("Не настроен","Not configured"):
      current?.status==="unavailable"?tr("Не определён","Unavailable"):"—";
    value.classList.toggle("is-selected",current?.status==="selected"&&!!current.interface);
    if(value.textContent!==label)value.textContent=label;
  }
  async function pollCurrentWAN() {
    if(wanPollPending||busy||loadFailed||document.hidden||!view?.config?.enabled||!document.getElementById("view-tproxy")?.classList.contains("active"))return;
    const previous=view;wanPollPending=true;
    try {
      const current=await fetchAPI({}, "?wanStatus=1");
      if(view===previous&&!busy){view.currentWAN=current;renderCurrentWAN();}
    } catch(e) {
      if(view===previous&&!busy){view.currentWAN={status:"unavailable"};renderCurrentWAN();}
    } finally{wanPollPending=false;}
  }
  function labels() {
    el("nav-label").textContent=tr("Настройки TProxy","TProxy Settings");
    if(document.getElementById("view-tproxy")?.classList.contains("active")) document.getElementById("crumb").textContent=el("nav-label").textContent;
    const items = {
      title:["Прозрачный прокси","Transparent proxy"],
      "onearm-label":["Один кабель LAN/WAN","Single-cable LAN/WAN"],
      "onearm-help":["Явно разрешает локальную сеть и модем на одном интерфейсе. Клиенты должны использовать IP M-UI как шлюз.","Explicitly allows clients and uplink on the same interface. Clients must use the M-UI host as their gateway."],
      "outbound-label":["Исходящий сетевой интерфейс","Outgoing network interface"],
      "outbound-help":["VPN или балансировщик для клиентов, независимо от других входов. Выберите «Правила маршрутизации», чтобы использовать настроенные правила.","VPN or policy group for clients only, independent of other inbounds. Choose “Routing rules” to use the configured routing rules."],
      "iface-label":["Входящий сетевой интерфейс","Incoming network interface"],
      "iface-help":["Интерфейс, через который поступает трафик клиентов: Ethernet (LAN/WAN) или Wi-Fi. Если точка доступа подключена к Ethernet, выберите Ethernet-порт. Системный трафик не перехватывается.","The interface receiving client traffic: Ethernet (LAN/WAN) or Wi-Fi. If the access point is connected by Ethernet, select the Ethernet port. Host traffic is not intercepted."],
      "port-label":["Порт TProxy","TProxy port"],
      "port-help":["Внутренний порт Mihomo, не публикуется в сеть.","Internal Mihomo port, not published to the network."],
      "scope-label":["Клиенты","Clients"],
      "scope-help":["Все устройства или только выбранные MAC-адреса.","All devices or selected MAC addresses."],
      "individual-label":["Индивидуальный маршрут","Individual route"],
      "individual-help":["Назначьте исходящее подключение или балансировщик клиенту по MAC-адресу. Можно указать имя. Локальные адреса и Tailscale не перехватываются.","Assign an outbound or group to a client by MAC address. An optional name identifies the client. Local addresses and Tailscale are not intercepted."],
      "individual-add":["Добавить клиента","Add client"],
      "policy-label":["Политика маршрутизации","Routing policy"],
      "policy-help":["Используются действующие правила и балансировщики Mihomo. Локальная сеть и Tailscale исключены из перехвата.","Uses existing Mihomo rules and groups. Local and Tailscale networks are excluded."],
      "limit-label":["DNS и IPv6","DNS and IPv6"],
      "limit-help":["Внешние IPv4 TCP/UDP-запросы перехватываются; локальный DNS не изменяется. IPv6 и прочий внешний непроксируемый трафик выбранных клиентов блокируются.","External IPv4 TCP/UDP is intercepted; local DNS is unchanged. IPv6 and other non-proxied external traffic of selected clients are blocked."],
      apply:["Включить / применить","Enable / apply"],disable:["Отключить","Disable"],refresh:["Обновить","Refresh"]
    };
    for (const [id, text] of Object.entries(items)) if (el(id)) el(id).textContent = tr(...text);

    el("scope").options[0].textContent=tr("Все клиенты","All clients");
    el("scope").options[1].textContent=tr("Выбранные клиенты","Selected clients");
    renderCurrentWAN();
  }
  function status(message) {el("status").textContent = message;}
  function actionButtons() {
    const supported = view?.supported === true && !loadFailed;
    el("apply").disabled=busy || !supported || !el("network").value || (el("scope").value==="selected" && chosen.size===0) || ((view?.config?.wanOptions||[]).length>0 && !el("outbound").value) || !individualRoutesValid();
    el("disable").disabled=busy || !supported || !view?.config?.enabled;
    el("network").disabled=busy || !supported;
    el("onearm").disabled=busy || !supported;
    el("outbound").disabled=busy || !supported;
    el("scope").disabled=busy || !supported;
    el("refresh").disabled=busy;
    el("individual-add").disabled=busy||!supported||individualRoutes.length>=128;
    el("individual-list").querySelectorAll("input,select,button").forEach(control=>control.disabled=busy||!supported||control.dataset.unavailable==="true");

  }
  function selection() {
    const index=el("network").value;
    if (index==="") return null;
    return networkChoices[Number(index)] || null;
  }
  function renderClients() {
    const box=el("clients");
    box.replaceChildren();
    if (el("scope").value!=="selected") { actionButtons(); return; }
    const net=selection();
    const rows = net && loadedNetwork===net.interface ? view.clients||[] : [];
    const list = new Map(rows.map(c=>[c.mac,c.ip]));
    for (const mac of chosen) if(!list.has(mac))list.set(mac,"");
    for (const [mac,ip] of list) {
      const label=document.createElement("label"); label.className="setting-row"; label.style.cursor="pointer";
      const input=document.createElement("input"); input.type="checkbox";input.checked=chosen.has(mac);
      input.disabled=busy;
      input.addEventListener("change",()=>{if(input.checked)chosen.add(mac);else chosen.delete(mac);actionButtons();});
      const text=document.createElement("span");text.textContent=(ip ? ip+"  ·  " : "")+mac;
      label.append(text,input);box.append(label);
    }
    const p=document.createElement("p");p.className="subtitle";
    p.textContent=tr("Введите MAC-адрес устройства вручную, если его нет в списке. Случайный MAC следует обновлять при его изменении.","Enter the MAC manually if it is not in the list. Update randomized MAC addresses when they change.");
    box.append(p);
    const row=document.createElement("div");row.style.display="flex";row.style.gap="8px";
    const input=document.createElement("input");input.placeholder="02:00:00:00:00:01";input.setAttribute("aria-label","MAC");input.disabled=busy;
    const add=document.createElement("button");add.type="button";add.className="outline-btn";add.textContent=tr("Добавить","Add");add.disabled=busy;
    add.addEventListener("click",()=>{const mac=input.value.trim().toLowerCase();if(!/^([0-9a-f]{2}:){5}[0-9a-f]{2}$/.test(mac)||parseInt(mac.slice(0,2),16)&1||mac==="00:00:00:00:00:00"){status(tr("Некорректный MAC-адрес","Invalid MAC address"));return;}chosen.add(mac);renderClients();});
    row.append(input,add);box.append(row);actionButtons();
  }
  function normalizedMAC(raw){return String(raw||"").trim().toLowerCase();}
  function individualRoutesValid(){
    const seen=new Set();
    const targets=view?.clientOutbounds||[];
    return individualRoutes.every(r=>{
      const mac=normalizedMAC(r.mac);
      if(!/^([0-9a-f]{2}:){5}[0-9a-f]{2}$/.test(mac)||parseInt(mac.slice(0,2),16)&1||mac==="00:00:00:00:00:00"||seen.has(mac)||!targets.includes(r.outbound))return false;
      seen.add(mac);return true;
    });
  }
  function individualModeHelp(){
    const mappings=view?.config?.wanOptions||[];
    const option=mappings.find(o=>o.outbound===el("outbound").value);
    const text=el("individual-mode");
    if(!mappings.length){text.textContent=tr("Индивидуальный маршрут имеет приоритет над правилами маршрутизации для выбранного клиента.","An individual route takes priority over routing rules for the selected client.");return;}
    const local=mappings.filter(o=>o.mode==="manual"&&o.localClientRoutes).map(o=>o.interface).join(", ");
    if(option?.mode==="manual"&&!option.localClientRoutes){
      text.textContent=tr("На выбранном интерфейсе индивидуальный маршрут M-UI не применяется: трафик следует правилам внешнего шлюза. Настройка сохраняется.","Individual M-UI routes do not apply on this interface: traffic follows the external gateway policy. Settings are retained.");
    }else if(option?.mode==="auto-primary"){
      text.textContent=local?tr("Индивидуальные маршруты действуют на "+local+". При переключении на внешний шлюз используются его правила, а при возврате индивидуальные маршруты восстанавливаются.","Individual routes apply on "+local+". On failover to an external gateway its own rules apply; individual routes resume on return."):tr("Индивидуальные маршруты сохранены, но ни один WAN не разрешает локальную маршрутизацию клиентов.","Routes are retained, but no WAN permits local client routing.");
    }else{text.textContent=tr("Индивидуальный маршрут имеет приоритет над правилами маршрутизации на этом интерфейсе.","An individual route takes priority over routing rules on this interface.");}
  }
  // A grouped native select is skipped by the shared SwiftUI picker;
  // legacy Chromium then renders its OS popup with mismatched theme colors.
  // Use a real DOM listbox with explicit, opaque, accessible colors.
  function closeIndividualPicker(focus=false){
    if(!openIndividualPicker)return;
    const p=openIndividualPicker;openIndividualPicker=null;
    p.menu.hidden=true;p.trigger.setAttribute("aria-expanded","false");
    if(focus&&p.trigger.isConnected)p.trigger.focus();
  }
  function individualPicker(select,index){
    const wrap=document.createElement("div");wrap.className="tproxy-target-picker";
    select.hidden=true;select.tabIndex=-1;select.setAttribute("aria-hidden","true");select.setAttribute("data-no-swift-picker","");
    const trigger=document.createElement("button");trigger.type="button";trigger.className="tproxy-target-trigger";
    trigger.setAttribute("aria-label",tr("Исходящее подключение","Outbound"));trigger.setAttribute("aria-haspopup","listbox");trigger.setAttribute("aria-expanded","false");
    const label=document.createElement("span");label.className="tproxy-target-value";trigger.append(label);
    const menu=document.createElement("div");menu.className="tproxy-target-menu";menu.id="tproxy-target-menu-"+index;menu.setAttribute("role","listbox");menu.setAttribute("aria-label",tr("Исходящие подключения","Outbounds"));menu.hidden=true;trigger.setAttribute("aria-controls",menu.id);
    const state={wrap,trigger,menu};
    const opts=[];
    const add=(option,parent)=>{
      if(option.hidden)return;
      const button=document.createElement("button");button.type="button";button.className="tproxy-target-option";button.setAttribute("role","option");button.tabIndex=-1;
      button.textContent=option.textContent;button.dataset.value=option.value;
      if(option.disabled){button.dataset.unavailable="true";button.disabled=true;button.setAttribute("aria-disabled","true");}
      button.addEventListener("click",()=>{
        if(button.disabled||select.disabled)return;
        select.value=option.value;select.dispatchEvent(new Event("change",{bubbles:true}));
        closeIndividualPicker(true);
      });
      button.addEventListener("keydown",event=>{
        const available=opts.filter(x=>!x.disabled);let i=available.indexOf(button);
        if(event.key==="Escape"){event.preventDefault();closeIndividualPicker(true);}
        else if(event.key==="ArrowDown"||event.key==="ArrowUp"||event.key==="Home"||event.key==="End"){
          event.preventDefault();i=event.key==="Home"?0:event.key==="End"?available.length-1:Math.max(0,Math.min(available.length-1,i+(event.key==="ArrowDown"?1:-1)));if(available[i])available[i].focus();
        }
      });
      opts.push(button);parent.append(button);
    };
    for(const child of select.children){
      if(child.tagName==="OPTGROUP"){
        const group=document.createElement("div");group.setAttribute("role","group");group.setAttribute("aria-label",child.label);
        const title=document.createElement("div");title.className="tproxy-target-group";title.textContent=child.label;group.append(title);
        for(const option of child.children)add(option,group);
        menu.append(group);
      }else if(child.tagName==="OPTION"){add(child,menu);}
    }
    const update=()=>{
      const selected=select.options[select.selectedIndex];label.textContent=selected?selected.textContent:tr("Выбрать исходящее","Select outbound");
      trigger.setAttribute("aria-label",tr("Исходящее подключение","Outbound")+": "+label.textContent);
      for(const option of opts)option.setAttribute("aria-selected",String(option.dataset.value===select.value));
    };
    const open=()=>{
      if(trigger.disabled||select.disabled)return;
      closeIndividualPicker();update();openIndividualPicker=state;menu.hidden=false;trigger.setAttribute("aria-expanded","true");
      const available=opts.filter(x=>!x.disabled);const chosenOption=available.find(x=>x.dataset.value===select.value)||available[0];
      if(chosenOption){chosenOption.focus();chosenOption.scrollIntoView({block:"nearest"});}
    };
    trigger.addEventListener("click",()=>{if(openIndividualPicker===state)closeIndividualPicker(true);else open();});
    trigger.addEventListener("keydown",event=>{if(event.key==="ArrowDown"||event.key==="ArrowUp"){event.preventDefault();open();}else if(event.key==="Escape")closeIndividualPicker(true);});
    wrap.addEventListener("focusout",()=>setTimeout(()=>{
      if(openIndividualPicker===state&&!wrap.contains(document.activeElement))closeIndividualPicker();
    },0));
    select.addEventListener("change",update);update();wrap.append(select,trigger,menu);return wrap;
  }
  document.addEventListener("click",event=>{if(openIndividualPicker&&!openIndividualPicker.wrap.contains(event.target))closeIndividualPicker();},true);
  function renderIndividualRoutes(){
    const list=el("individual-list"),macs=el("individual-macs");closeIndividualPicker();list.replaceChildren();macs.replaceChildren();
    const net=selection();
    const clients=net&&loadedNetwork===net.interface?(view?.clients||[]):[];
    for(const client of clients){
      const op=document.createElement("option");op.value=client.mac;op.label=client.ip||"";macs.append(op);
    }
    for(let i=0;i<individualRoutes.length;i++){
      const r=individualRoutes[i],row=document.createElement("div");
      row.className="setting-row";row.style.display="grid";row.style.gridTemplateColumns="repeat(auto-fit,minmax(min(100%,145px),1fr))";row.style.gap="8px";
      const mac=document.createElement("input");mac.setAttribute("list","tproxy-individual-macs");mac.setAttribute("aria-label",tr("MAC-адрес клиента","Client MAC address"));mac.placeholder="02:00:00:00:00:01";mac.value=r.mac||"";mac.autocomplete="off";mac.spellcheck=false;
      const name=document.createElement("input");name.setAttribute("aria-label",tr("Имя клиента","Client name"));name.placeholder=tr("Имя (необязательно)","Name (optional)");name.value=r.name||"";name.maxLength=128;
      const target=document.createElement("select");target.setAttribute("aria-label",tr("Исходящее подключение","Outbound"));
      const placeholder=document.createElement("option");placeholder.value="";placeholder.textContent=tr("Выбрать исходящее","Select outbound");target.append(placeholder);
      const addGroup=(label,values)=>{
        if(!values.length)return;
        const group=document.createElement("optgroup");group.label=label;
        for(const value of values){const o=document.createElement("option");o.value=value;o.textContent=value===currentWAN?tr("Текущий интерфейс / правила маршрутизации","Current interface / routing rules"):value;group.append(o);}
        target.append(group);
      };
      const available=view?.clientOutbounds||[];
      addGroup(tr("Сетевой интерфейс","Network interface"),available.includes(currentWAN)?[currentWAN]:[]);
      addGroup(tr("Балансировщики","Policy groups"),view?.clientGroups||[]);
      addGroup(tr("Отдельные подключения","Individual outbounds"),view?.clientProxies||available.filter(x=>x!==currentWAN));
      if(r.outbound&&!(view?.clientOutbounds||[]).includes(r.outbound)){const o=document.createElement("option");o.value=r.outbound;o.textContent=r.outbound+" ("+tr("недоступно","unavailable")+")";o.disabled=true;target.append(o);}
      target.value=r.outbound||"";
      const remove=document.createElement("button");remove.type="button";remove.className="outline-btn";remove.textContent=tr("Удалить","Remove");
      mac.addEventListener("input",()=>{r.mac=mac.value;actionButtons();});name.addEventListener("input",()=>{r.name=name.value;actionButtons();});target.addEventListener("change",()=>{r.outbound=target.value;actionButtons();});
      remove.addEventListener("click",()=>{individualRoutes.splice(i,1);hadIndividualRoutes=true;renderIndividualRoutes();});
      row.append(mac,name,individualPicker(target,i),remove);list.append(row);
    }
    individualModeHelp();actionButtons();
  }
  function renderNetworkOptions(c={}) {
    networkChoices=el("onearm").checked?(view?.oneArmNetworks||[]):(view?.networks||[]);
    if(el("onearm").checked && c.oneArm && c.interface && c.gateway && !networkChoices.some(n=>n.interface===c.interface && n.subnet===c.subnet && n.gateway===c.gateway)) {
      networkChoices=[...networkChoices,{interface:c.interface,subnet:c.subnet,gateway:c.gateway}];
    }
    const select=el("network");select.replaceChildren();
    const placeholder=document.createElement("option");placeholder.value="";placeholder.textContent=tr("Выбрать интерфейс","Select interface");select.append(placeholder);
    networkChoices.forEach((n,i)=>{
      const op=document.createElement("option");op.value=String(i);op.textContent=n.interface+" · "+n.subnet+(n.gateway?" → "+n.gateway:"");select.append(op);
      if(c.interface===n.interface && c.subnet===n.subnet && (!n.gateway||c.gateway===n.gateway))select.value=String(i);
    });
    actionButtons();
  }
  function renderOutboundOptions(selected="") {
    const outbound=el("outbound");outbound.replaceChildren();
    const mappings=view?.config?.wanOptions||[];
    const add=(value,text,disabled=false,help="")=>{
      const op=document.createElement("option");op.value=value;op.textContent=text;op.disabled=disabled;if(help)op.dataset.tproxyWanHelp=help;outbound.append(op);
    };
    if(mappings.length){
      el("outbound-label").textContent=tr("Исходящий сетевой интерфейс","Outgoing network interface");
      el("outbound-help").textContent=tr("Выбор канала для клиентов TProxy. В автоматическом режиме указанный интерфейс основной; правила маршрутизации сохраняются.","Choose the WAN for TProxy clients. Automatic mode prefers the indicated interface and preserves routing rules.");
      if(!mappings.some(o=>o.outbound===selected))add("",tr("Выбрать режим WAN","Select WAN mode"),true);
      for(const o of mappings){
        const label=o.mode==="manual"?tr("Только ","Only ")+o.interface:tr("Автоматически (","Automatic (")+o.interface+tr(" основной)"," preferred)");
        const help=o.mode==="auto-primary"?tr("В автоматическом режиме используется выбранный основной интерфейс. При его недоступности трафик временно перенаправляется через резервный интерфейс. После восстановления основного интерфейса переключение обратно происходит автоматически.","Automatic mode uses the selected primary interface. If it becomes unavailable, traffic is temporarily redirected through the backup interface. When the primary interface recovers, traffic switches back automatically."):"";
        add(o.outbound,label,false,help);
      }
    }else if(el("onearm").checked){
      el("outbound-label").textContent=tr("Исходящий сетевой интерфейс","Outgoing network interface");
      el("outbound-help").textContent=tr("Соответствие интерфейсов и WAN-режимов ещё не настроено. Сохранённый выход остаётся доступен.","Interface-to-WAN-mode mapping is not configured. The saved outbound remains available.");
      const saved=view?.config?.outbound||"";
      // A pre-mapping installation remains usable but cannot expose a long
      // subscription node list in the single-cable gateway selector.
      if(saved){add(saved,tr("Сохранённый выход: ","Saved outbound: ")+saved);selected=saved;}
      else {add("",tr("Правила маршрутизации (WAN не настроен)","Routing rules (WAN not configured)"));selected="";}
    }else{
      el("outbound-label").textContent=tr("Исходящий сетевой интерфейс","Outgoing network interface");
      el("outbound-help").textContent=tr("VPN или балансировщик для клиентов, независимо от других входов. Выберите «Правила маршрутизации», чтобы использовать настроенные правила.","VPN or policy group for clients only, independent of other inbounds. Choose “Routing rules” to use the configured routing rules.");
      add("",tr("Правила маршрутизации","Routing rules"));
      for(const name of view?.outbounds||[])add(name,name);
      if(selected && !(view?.outbounds||[]).includes(selected))add(selected,selected+" ("+tr("недоступен","unavailable")+")");
    }
    outbound.value=selected;
    if(mappings.length && !mappings.some(o=>o.outbound===selected))outbound.value="";
    actionButtons();
  }
  function render(v) {
    view=v;labels();
    const c=v.config||{};
    el("onearm").checked=c.oneArm===true;
    renderNetworkOptions(c);
    renderOutboundOptions(c.outbound||"");
    chosen=new Set(c.clients||[]);loadedNetwork=v.clientInterface||null;
    individualRoutes=(c.individualRoutes||[]).map(r=>({...r}));hadIndividualRoutes=Array.isArray(c.individualRoutes);
    el("scope").value=chosen.size?"selected":"all";
    el("port").value=String(v.port||17893);
    status(!v.supported?tr("Недоступно","Unavailable")+": "+(v.reason||""):v.active?tr("Активен — правила подтверждены","Active — rules verified"):c.enabled?tr("Включён, но не готов","Enabled, not ready")+(v.reason?": "+v.reason:""):tr("Выключен","Disabled"));
    renderClients();renderIndividualRoutes();actionButtons();
  }
  async function fetchAPI(opts, query="") {
    // api() is the panel's authenticated, base-path-aware API.
    return api("/api/tproxy"+query,opts||{});
  }
  async function load() {
    if(busy)return;
    busy=true;loadFailed=false;actionButtons();
    status(tr("Загрузка настроек TProxy…","Loading TProxy settings…"));
    try {
      const v=await fetchAPI();
      if(!v || typeof v.supported!=="boolean" || !v.config)throw new Error(tr("Некорректный ответ сервера","Invalid server response"));
      render(v);
    } catch(e){
      loadFailed=true;
      if(view){view.currentWAN={status:"unavailable"};renderCurrentWAN();}
      status(tr("Не удалось загрузить настройки TProxy. Нажмите «Обновить». ","Could not load TProxy settings. Click Refresh. ")+(e?.message||""));
    }
    finally{busy=false;actionButtons();}
  }
  async function change(enabled) {
    if(busy||loadFailed||!view?.supported)return;
    const n=selection();const c=view.config||{};
    if(enabled && (!n||(el("scope").value==="selected" && !chosen.size)||((c.wanOptions||[]).length && !el("outbound").value)||!individualRoutesValid()))return;
    const input={enabled,interface:n?.interface||c.interface||"",subnet:n?.subnet||c.subnet||"",clients:el("scope").value==="selected"?Array.from(chosen):[]};
    if(el("onearm").checked||(!enabled&&c.oneArm)){input.oneArm=true; input.gateway=n?.gateway||c.gateway||"";}
    if(el("outbound").value)input.outbound=el("outbound").value;
    if(Array.isArray(c.wanOptions))input.wanOptions=c.wanOptions;
    if(hadIndividualRoutes||individualRoutes.length)input.individualRoutes=enabled?individualRoutes.map(r=>({mac:normalizedMAC(r.mac),name:String(r.name||"").trim(),outbound:r.outbound})):c.individualRoutes||[];
    if(enabled&&input.oneArm&&!await muiConfirm(tr("Один кабель LAN/WAN: подтвердите, что клиенты используют IP M-UI как шлюз, а ICMP redirect отключён. Трафик самого модема не перехватывается.","Single-cable mode: confirm clients use the M-UI host as gateway and ICMP redirects are disabled. The modem’s own traffic is not intercepted.")))return;
    if(!await muiConfirm(enabled?tr("Применить TProxy к выбранной локальной сети? При первом включении Mihomo кратковременно перезапустится. При отказе прокси внешний трафик выбранных клиентов блокируется.","Apply TProxy to this LAN? Mihomo restarts briefly on first activation. If the proxy fails, the selected clients' external traffic is blocked."):tr("Отключить TProxy? Клиенты снова будут использовать обычный шлюз.","Disable TProxy? Clients will use the ordinary gateway again.")))return;
    busy=true;actionButtons();
    try {render(await fetchAPI({method:"POST",body:JSON.stringify(input)}));}
    catch(e){status(e.message);}
    finally{busy=false;actionButtons();}
  }
  el("apply").onclick=()=>change(true);el("disable").onclick=()=>change(false);el("refresh").onclick=load;
  el("individual-add").onclick=()=>{if(busy||loadFailed||!view?.supported)return;individualRoutes.push({mac:"",name:"",outbound:""});hadIndividualRoutes=true;renderIndividualRoutes();};
  el("network").onchange=async()=>{
    chosen.clear();renderClients();renderIndividualRoutes();const n=selection();if(!n)return;
    try {
      const v=await fetchAPI({}, "?interface="+encodeURIComponent(n.interface));
      if(selection()?.interface===n.interface){view.clients=v.clients||[];loadedNetwork=v.clientInterface||null;renderClients();renderIndividualRoutes();}
    } catch(e){status(e.message);}
  };
  el("onearm").onchange=()=>{chosen.clear();loadedNetwork=null;renderNetworkOptions();renderOutboundOptions(view?.config?.outbound||"");renderClients();renderIndividualRoutes();};
  el("outbound").onchange=()=>{individualModeHelp();actionButtons();};
  el("scope").onchange=renderClients;
  window.addEventListener("mui-langchange",()=>{
    const selected=el("outbound").value;labels();
    if(view){renderOutboundOptions(selected);renderClients();renderIndividualRoutes();}
    else if(!busy&&!loadFailed){status(tr("Откройте вкладку или нажмите «Обновить» для загрузки настроек.","Open this tab or click Refresh to load settings."));actionButtons();}
  });
  window.MUITProxy={load};
  setInterval(pollCurrentWAN,5000);
  labels();
  actionButtons();
  // Navigation can happen before this later script has finished loading.
  // The main page's optional MUITProxy.load() then did nothing; recover here.
  if(document.getElementById("view-tproxy")?.classList.contains("active"))load();
})();
