(() => {
  const header = document.querySelector('.titlebar')
  const community = header?.querySelector('.titlebar-community')
  const wardrobe = header?.querySelector('#wardrobe-toggle')
  const update = header?.querySelector('#update-button')
  const profile = header?.querySelector('#account-button')
  const setting = document.querySelector('#holiday-decorations')
  const speed = document.querySelector('#holiday-snow-speed')
  const speedValue = document.querySelector('#holiday-snow-speed-value')
  if (![header, community, wardrobe, update, profile, setting, speed, speedValue].every(Boolean)) return

  const media = matchMedia('(prefers-reduced-motion: reduce)')
  const root = document.documentElement
  const art = document.createElement('div')
  art.className = 'winter-garland'
  art.hidden = true
  art.setAttribute('aria-hidden', 'true')
  const poster = document.createElement('img')
  poster.alt = ''
  const film = document.createElement('video')
  film.muted = film.defaultMuted = film.loop = film.playsInline = true
  film.preload = 'none'
  film.hidden = true
  const snow = document.createElement('canvas')
  snow.width = 212
  snow.height = 42
  art.append(poster, film, snow)
  header.append(art)
  if (getComputedStyle(header).position === 'static') header.style.position = 'relative'

  const ctx = snow.getContext('2d')
  let enabled = false
  let animated = false
  let frame = 0
  let time = 0
  let seconds = .9

  function drawSnow() {
    if (!ctx) return
    ctx.clearRect(0, 0, snow.width, snow.height)
    for (let i = 0; i < 13; i++) {
      const life = (seconds / 4 + i * .173) % 1
      const x = 9 + (i * 43) % 194 + Math.sin(life * 2 * Math.PI + i) * 2
      const y = 4 + life * 36
      const opacity = Math.sin(Math.PI * life) * (.27 + i % 4 * .09)
      ctx.fillStyle = 'rgba(215,228,237,' + opacity + ')'
      ctx.fillRect(Math.round(x), Math.round(y), 1, 1)
    }
  }

  function tick(now) {
    if (!animated) return
    if (time) seconds = (seconds + Math.min(50, now - time) / 1000 * speed.valueAsNumber / 100) % 4
    time = now
    drawSnow()
    frame = requestAnimationFrame(tick)
  }

  function showPoster() {
    film.hidden = true
    poster.hidden = false
  }

  function syncAnimation() {
    const active = !art.hidden && !document.hidden && !media.matches && !root.hasAttribute('data-studio-still')
    if (active === animated) return
    animated = active
    if (active) {
      if (!film.getAttribute('src')) film.src = 'assets/holiday-garland.webm'
      film.play().catch(showPoster)
      frame = requestAnimationFrame(tick)
    } else {
      film.pause()
      showPoster()
      cancelAnimationFrame(frame)
      time = 0
      ctx?.clearRect(0, 0, snow.width, snow.height)
    }
  }

  function layout() {
    const box = header.getBoundingClientRect()
    const from = community.getBoundingClientRect().right - box.left + 8
    const right = update.getClientRects().length ? update : wardrobe
    const to = right.getBoundingClientRect().left - box.left - 8
    const width = Math.min(424, Math.floor(to - from))
    art.hidden = !enabled || width < 240
    if (!art.hidden) {
      if (!poster.getAttribute('src')) poster.src = 'assets/holiday-garland.webp'
      art.style.width = width + 'px'
      art.style.left = Math.round((from + to - width) / 2) + 'px'
    }
    syncAnimation()
  }

  function setEnabled(value) {
    enabled = value
    speed.disabled = !value
    layout()
  }

  function updateSpeedLabel() {
    speedValue.value = speed.value + ' %'
  }

  function applySettings(settings) {
    setting.checked = settings.holidayDecorations !== false
    speed.value = settings.holidaySnowSpeed || 100
    updateSpeedLabel()
    setEnabled(setting.checked)
  }

  window.SintetHolidayGarland = {applySettings}
  film.addEventListener('playing', () => {
    if (!animated) return
    film.hidden = false
    poster.hidden = true
  })
  film.addEventListener('error', showPoster)
  setting.addEventListener('input', () => setEnabled(setting.checked))
  speed.addEventListener('input', updateSpeedLabel)
  media.addEventListener('change', syncAnimation)
  document.addEventListener('visibilitychange', syncAnimation)
  new MutationObserver(syncAnimation).observe(root, {attributeFilter: ['data-studio-still']})
  const observer = new ResizeObserver(layout)
  for (const element of [header, community, wardrobe, update, profile]) observer.observe(element)
  layout()
})()
