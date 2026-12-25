export function mountPix() {
 document.getElementById('pix-settings-slot').insertAdjacentHTML('afterend', `<article class="preference-card wide">
 <label class="check-label"><input type="checkbox" id="pix-pet-enabled">Питомец PIX</label>
 <p class="preference-hint">Питомец доступен аккаунтам с бейджем «Тестировщик».</p>
</article>`);
 document.body.insertAdjacentHTML('beforeend', `<dialog id="pix-access-dialog" class="pix-access-dialog sintet-primary-modal" aria-labelledby="pix-access-title" aria-describedby="pix-access-description" data-free-stage="initial">
 <section id="pix-access-initial" class="pix-access-step">
 <h2 id="pix-access-title">Система агентов сейчас временно недоступна</h2>
 <p id="pix-access-description"></p>
 <footer class="pix-access-actions">
  <button type="button" id="pix-access-support">Написать нам</button>
  <button type="button" id="pix-free-open">Free</button>
  <button type="button" id="pix-access-dismiss" class="primary" autofocus>Закрыть</button>
 </footer>
 </section>
 <form id="pix-free-offer" class="pix-access-step" aria-labelledby="pix-free-title" aria-describedby="pix-free-description" hidden>
  <header class="pix-free-header">
   <div class="pix-free-brand-icon" aria-hidden="true"><img src="assets/brand/pix-icon.svg" alt="" width="54" height="54"></div>
   <h2 id="pix-free-title" tabindex="-1">Оформление тарифа</h2>
   <p class="pix-free-subtitle">Предварительная бронь</p>
   <p id="pix-free-description">12 месяцев вычислений Sintet в пределах квоты. Со своим ключом API – без оплаты Sintet; провайдер может взимать плату. Доступ пока закрыт.</p>
  </header>
  <dl class="pix-free-order-rows">
   <div class="pix-free-order-row"><dt>Ваш план</dt><dd>Sintet Agents Free</dd></div>
   <div class="pix-free-order-row"><dt>Срок</dt><dd>12 месяцев</dd></div>
   <div class="pix-free-order-row"><dt>Начало срока</dt><dd>После публичного запуска</dd></div>
   <div class="pix-free-order-row"><dt>К оплате сейчас</dt><dd><span>0 ₴</span><small class="pix-free-payment-note">Без карты и платежа</small></dd></div>
  </dl>
  <div class="pix-free-checks">
   <label class="pix-free-check"><input type="checkbox" id="pix-free-age" required><span>Мне исполнилось 18 лет.</span></label>
   <label class="pix-free-check"><input type="checkbox" id="pix-free-terms" required><span>Я понимаю условия и то, что сейчас доступ к агентам не предоставляется.</span></label>
  </div>
  <p id="pix-free-error" role="alert" hidden>Не удалось подтвердить резерв. Попробуй ещё раз позднее.</p>
  <footer class="pix-access-actions">
   <button type="button" id="pix-free-back">Назад</button>
   <button type="submit" id="pix-free-submit" class="primary" disabled>Зарезервировать Free</button>
  </footer>
 </form>
 <section id="pix-free-loading" class="pix-access-step" hidden>
  <div class="pix-free-loader" aria-hidden="true"></div>
  <h2 id="pix-free-loading-title" tabindex="-1">Подтверждение</h2>
  <p id="pix-free-loading-description">Один момент…</p>
 </section>
 <section id="pix-free-done" class="pix-access-step" hidden>
  <h2 id="pix-free-done-title" tabindex="-1">Спасибо за использование Sintet!</h2>
  <p id="pix-free-done-description">Резерв подтверждён. Доступ пока закрыт; год начнётся после публичного запуска агентов Sintet.</p>
  <footer class="pix-access-actions">
   <button type="button" id="pix-free-close" class="primary">Закрыть</button>
  </footer>
 </section>
</dialog><div id="pix-pet" hidden>
 <button type="button" class="pix-model" aria-label="Питомец PIX" aria-controls="pix-entry" aria-expanded="false"><canvas aria-hidden="true"></canvas></button>
 <div class="pix-music-notes" aria-hidden="true">
  <canvas class="pix-note-canvas"></canvas>
  <svg viewBox="0 0 24 24"><path d="M9 17V5l11-2v12M9 17c0 1.1-1.2 2-2.7 2s-2.7-.9-2.7-2 1.2-2 2.7-2 2.7.9 2.7 2Zm11-2c0 1.1-1.2 2-2.7 2s-2.7-.9-2.7-2 1.2-2 2.7-2 2.7.9 2.7 2Z"/></svg>
  <svg viewBox="0 0 24 24"><path d="M9 18V4c2 2.7 4 3.4 7 4M9 18c0 1.2-1.3 2.2-2.9 2.2S3.2 19.2 3.2 18s1.3-2.2 2.9-2.2S9 16.8 9 18Z"/></svg>
  <svg viewBox="0 0 24 24"><path d="M9 17V5l11-2v12M9 17c0 1.1-1.2 2-2.7 2s-2.7-.9-2.7-2 1.2-2 2.7-2 2.7.9 2.7 2Zm11-2c0 1.1-1.2 2-2.7 2s-2.7-.9-2.7-2 1.2-2 2.7-2 2.7.9 2.7 2Z"/></svg>
 </div>
 <div class="pix-reply">
  <div class="pix-reply-trail"><i></i><i></i><i></i></div>
  <div class="pix-reply-card"><span aria-hidden="true"></span><button class="pix-local-nav" type="button" hidden></button><details class="pix-conversation" hidden><summary>История разговора</summary><ol></ol></details></div>
 </div>
 <span class="pix-announcement" role="status" aria-live="polite"></span>
 <form id="pix-entry" class="pix-entry" inert autocomplete="off">
  <input type="text" maxlength="500" aria-label="Написать PIX" placeholder="Написать PIX">
  <button type="button" class="pix-resume" hidden aria-label="Продолжить задачу" title="Продолжить задачу"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M7 4l8 6-8 6z"/></svg></button>
  <button aria-label="Остановить задачу" title="Остановить задачу" class="pix-stop" type="button" hidden><svg viewBox="0 0 20 20" aria-hidden="true"><rect x="5" y="5" width="10" height="10" rx="2"/></svg></button>
  <button aria-label="Отправить" type="submit"><svg viewBox="0 0 20 20" aria-hidden="true"><path d="M10 16V4M5 9l5-5 5 5"/></svg></button>
 </form>
</div>`);
}
