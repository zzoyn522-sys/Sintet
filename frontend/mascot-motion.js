(() => {
  const home = document.querySelector('#home')
  const mascot = home?.querySelector('.mascot-art')
  const sprite = mascot?.querySelector('.mascot-sprite')
  const original = sprite?.querySelector('img:not(.mascot-blink)')
  const play = home?.querySelector('#play')
  if (!original || !play) return

  const root = document.documentElement
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  const canvas = document.createElement('canvas')
  canvas.className = 'mascot-glyphs'
  canvas.hidden = true
  canvas.setAttribute('aria-hidden', 'true')
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  sprite.append(canvas)

  const font = '16px "DejaVu Sans Mono", monospace'
  // WebKit/Linux and Windows text rasterizers cover very different fractions
  // of these ~3px glyphs. Keep the existing Windows artwork; on Linux use the
  // same normalized outlined glyphs in SVG and canvas, with DPR-calibrated ink.
  const canonical = root.dataset.platform === 'linux' && typeof Path2D === 'function'
  const glyphPaths = new Map()
  let glyphStroke = 0
  if (canonical) {
    const suffix = (devicePixelRatio || 1) >= 1.5 ? '-linux-hidpi.svg' : '-linux.svg'
    original.src = original.src.replace(/\.svg$/, suffix)
    const blink = sprite.querySelector('.mascot-blink')
    if (blink) blink.src = blink.src.replace(/\.svg$/, suffix)
    sprite.dataset.canonicalAscii = ''
  }
  const tau = Math.PI * 2
  const clamp = (n, low, high) => Math.min(high, Math.max(low, n))
  const unit = n => clamp(n, 0, 1)
  const smooth = n => n * n * (3 - 2 * n)
  const siteCharacters = new Set(['steve', 'alex', 'creeper', 'enderman', 'pig'])
  const animations = new Set(['idle', 'braindance', 'spin', 'walk', 'hop', 'float', 'look', 'stretch'])
  let desiredFile = ''
  let desired = 'ascii'
  let animation = 'idle'
  let speed = 100
  let actor = null
  let actorCharacter = ''
  let hideTimer = 0
  let actorRequest = 0
  let artwork = null
  let mode = ''
  let frame = 0
  let timer = 0
  let began = null
  let previousPaint = -Infinity
  let rasterKey = ''
  let rasterOffset = [0, 0]
  let glyphAtlas = null
  let previousMix = ''

  // Rasterize the eight glyph shapes at native device-pixel resolution for
  // fractional baseline phases. Reuse compact alpha masks and one output
  // ImageData per frame. This replaces all per-glyph canvas drawing with a
  // single upload of transparent pixels, without depending on GPU acceleration.
  const tileLeft = -6.5, tileTop = -14, tileWidth = 13, tileHeight = 18
  const phases = 8
  function ensureGlyphAtlas() {
    const key = canvas.width + ':' + canvas.height
    if (glyphAtlas?.key === key) return glyphAtlas
    const sx = canvas.width / artwork.width, sy = canvas.height / artwork.height
    const width = Math.max(1, Math.ceil(tileWidth * sx) + 2)
    const height = Math.max(1, Math.ceil(tileHeight * sy) + 2)
    const glyphs = [...glyphPaths.entries()]
    const total = glyphs.length * phases * phases
    if (!total) return null
    const columns = 32
    const surface = document.createElement('canvas')
    surface.width = columns * width
    surface.height = Math.ceil(total / columns) * height
    const raster = surface.getContext('2d', {willReadFrequently: true})
    if (!raster) return null
    for (const [gi, [, path]] of glyphs.entries()) {
      for (let py = 0; py < phases; py++) {
        for (let px = 0; px < phases; px++) {
          const index = (gi * phases + py) * phases + px
          const x = (index % columns) * width, y = Math.floor(index / columns) * height
          raster.setTransform(sx, 0, 0, sy,
            x + px / phases - tileLeft * sx, y + py / phases - tileTop * sy)
          raster.fillStyle = raster.strokeStyle = '#fff'
          raster.lineWidth = glyphStroke
          raster.lineJoin = 'round'
          raster.fill(path)
          raster.stroke(path)
        }
      }
    }
    const rgba = raster.getImageData(0, 0, surface.width, surface.height).data
    const masks = []
    for (let index = 0; index < total; index++) {
      const x = (index % columns) * width, y = Math.floor(index / columns) * height
      const points = []
      for (let dy = 0; dy < height; dy++) {
        for (let dx = 0; dx < width; dx++) {
          const a = rgba[((y + dy) * surface.width + x + dx) * 4 + 3]
          if (a) points.push(dx, dy, a)
        }
      }
      masks.push(Uint8Array.from(points))
    }
    const indexFor = new Map(glyphs.map(([glyph], i) => [glyph, i]))
    for (const row of artwork.rows) {
      for (const art of row.atlas) {
        if (!art) continue
        art.tile = {index:indexFor.get(art.glyph), rgb:[1,3,5].map(i=>parseInt(art.tone.slice(i, i+2),16))}
      }
    }
    glyphAtlas = {key, surface, width, height, masks, sx, sy,
      frame:ctx.createImageData(canvas.width, canvas.height)}
    return glyphAtlas
  }
  function compositeGlyph(raster, art, x, y, alpha, left, top, offset) {
    const {sx, sy, masks, frame} = raster
    const qx = Math.round(((x + tileLeft - left) * sx + offset[0]) * phases)
    const qy = Math.round(((y + tileTop - top) * sy + offset[1]) * phases)
    const ox = Math.floor(qx / phases), oy = Math.floor(qy / phases)
    const px = qx - ox * phases, py = qy - oy * phases
    const points = masks[(art.tile.index * phases + py) * phases + px]
    if (!points) return
    const {data, width, height} = frame, [r,g,b] = art.tile.rgb
    for (let i=0;i<points.length;i+=3) {
      const xx=ox+points[i], yy=oy+points[i+1]
      if (xx<0 || yy<0 || xx>=width || yy>=height) continue
      const index=(yy*width+xx)*4
      const sa=points[i+2]*alpha
      const da=data[index+3]*(1-sa/255)
      const combined=sa+da
      if (da>0 && combined>0) {
        data[index]=(r*sa+data[index]*da)/combined
        data[index+1]=(g*sa+data[index+1]*da)/combined
        data[index+2]=(b*sa+data[index+2]*da)/combined
      } else {
        data[index]=r; data[index+1]=g; data[index+2]=b
      }
      data[index+3]=combined
    }
  }

  function canAnimate() {
    return desired === 'ascii' && artwork && !reduced.matches && !document.hidden &&
      !root.hasAttribute('data-studio-still') && !home.classList.contains('hidden') &&
      mascot.getClientRects().length > 0 && getComputedStyle(mascot).visibility === 'visible'
  }

  function paint(p, context = ctx, offset = rasterOffset) {
    const {left, top, width, height, rows} = artwork
    const yaw = tau * smooth(p)
    const settleEdge = Math.sin(p * Math.PI)
    context.setTransform(1, 0, 0, 1, 0, 0)
    context.clearRect(0, 0, canvas.width, canvas.height)
    context.setTransform(canvas.width / width, 0, 0, canvas.height / height,
      offset[0] - left * canvas.width / width, offset[1] - top * canvas.height / height)
    context.font = font
    context.textAlign = 'center'
    context.textBaseline = 'alphabetic'
    const raster = canonical ? ensureGlyphAtlas() : null
    if (raster) raster.frame.data.fill(0)

    for (const row of rows) {
      const {y, cells, atlas, apertures} = row
      const last = atlas.length - 1
      for (const cell of cells) {
        const {x, longitude, faceLongitude, edge} = cell
        // The display lattice is fixed. Only its sampled surface longitude changes.
        const surface = longitude - yaw
        const sample = (1 + Math.sin(surface)) * .5 * last
        const index = clamp(Math.round(sample), 0, last)
        const art = edge ? cell.art : atlas[index]
        let opacity = 1
        if (apertures.length && !edge) {
          const rotation = faceLongitude - yaw
          const visibleLongitude = Math.atan2(Math.sin(rotation), Math.cos(rotation))
          const feather = .014 / Math.max(.32, Math.cos(faceLongitude))
          for (const [from, to] of apertures) {
            const depth = Math.min(visibleLongitude - from, to - visibleLongitude)
            opacity = Math.min(opacity, 1 - smooth(unit(.5 + depth / (2 * feather))))
          }
          if (opacity < .02) continue
        }
        // Move source glyphs fractionally along the longitude, never the outline.
        const drift = edge ? 0 : (index - sample) * 5 * settleEdge
        if (raster && art.tile) {
          compositeGlyph(raster, art, x + drift, y, opacity, left, top, offset)
        } else if (canonical) {
          context.globalAlpha = opacity
          context.fillStyle = art.tone
          const glyphPath = glyphPaths.get(art.glyph)
          if (!glyphPath) continue
          context.save()
          context.translate(x + drift, y)
          context.fill(glyphPath)
          context.strokeStyle = art.tone
          context.lineWidth = glyphStroke
          context.lineJoin = 'round'
          context.stroke(glyphPath)
          context.restore()
        } else {
          context.globalAlpha = opacity
          context.fillStyle = art.tone
          context.fillText(art.glyph, x + drift, y)
        }
      }
    }
    context.globalAlpha = 1
    if (raster) context.putImageData(raster.frame, 0, 0)
  }

  function inkCenter({data, width}) {
    let amount = 0, x = 0, y = 0
    for (let i = 3; i < data.length; i += 4) {
      const alpha = data[i]
      if (!alpha) continue
      const pixel = (i - 3) / 4
      amount += alpha
      x += alpha * (pixel % width)
      y += alpha * Math.floor(pixel / width)
    }
    return amount ? [x / amount, y / amount] : null
  }

  // SVG text anchoring/hinting and canvas text rasterization do not share an
  // exact ink origin. Align the resting canvas pose to the artwork once per
  // backing resolution, without moving the sprite or applying a DPR constant.
  function alignRaster(density) {
    const key = [canvas.width, canvas.height, density].join(':')
    if (key === rasterKey) return
    rasterOffset = [0, 0]
    const scratch = document.createElement('canvas')
    scratch.width = canvas.width
    scratch.height = canvas.height
    const reference = scratch.getContext('2d', {willReadFrequently: true})
    if (!reference) return
    try {
      reference.drawImage(original, 0, 0, scratch.width, scratch.height)
      const rest = inkCenter(reference.getImageData(0, 0, scratch.width, scratch.height))
      paint(0, reference, [0, 0])
      const motion = inkCenter(reference.getImageData(0, 0, scratch.width, scratch.height))
      if (rest && motion) {
        rasterOffset = rest.map((point, axis) => clamp(point - motion[axis], -2 * density, 2 * density))
        rasterKey = key
      }
    } catch {
      // Smooth handoff also works if a renderer disallows image readback.
    }
  }

  function settle() {
    cancelAnimationFrame(frame)
    frame = 0
    mode = ''
    sprite.style.removeProperty('--mascot-motion-mix')
    previousMix = ''
    canvas.hidden = true
  }

  function schedule() {
    clearTimeout(timer)
    if (!canAnimate()) return
    timer = setTimeout(() => {
      if (!mode) begin('idle')
    }, 4300)
  }

  function tick(now) {
    if (!canAnimate()) {
      settle()
      return
    }
    if (began === null) began = now
    const p = (now - began) / (mode === 'turn' ? 4050 : 5850)
    if (p >= 1) {
      settle()
      schedule()
      return
    }
    if (now - previousPaint >= 29) {
      paint(p)
      previousPaint = now
      canvas.hidden = false
    }
    // Only blend while both renderers are showing essentially the same pose.
    const mix = String(smooth(unit(Math.min(p, 1 - p) / .04)))
    if (!canonical || mix !== previousMix) {
      sprite.style.setProperty('--mascot-motion-mix', mix)
      previousMix = mix
    }
    frame = requestAnimationFrame(tick)
  }

  function begin(next) {
    if (!canAnimate() || mode) return
    clearTimeout(timer)
    cancelAnimationFrame(frame)
    const {width, height} = original.getBoundingClientRect()
    if (!(width > 0 && height > 0)) return
    const density = Math.max(1, Math.min(devicePixelRatio || 1, 2))
    const pixelWidth = Math.ceil(width * density)
    if (canvas.width !== pixelWidth) canvas.width = pixelWidth
    const pixelHeight = Math.ceil(height * density)
    if (canvas.height !== pixelHeight) canvas.height = pixelHeight
    alignRaster(density)
    mode = next
    began = null
    previousPaint = -Infinity
    frame = requestAnimationFrame(tick)
  }

  function sync() {
    if (desired === 'hidden') return
    if (!canAnimate()) {
      clearTimeout(timer)
      settle()
    } else if (!mode) schedule()
  }

  function removeActor() {
    actor?.dispose()
    actor = null
    actorCharacter = ''
    sprite.classList.remove('home-actor-ready')
  }

  function applyChoice() {
    const selected = root.dataset.homeMascot
    const file = selected === 'custom' ? root.dataset.mascotFile || '' : ''
    const next = siteCharacters.has(selected) || selected === 'hidden' || file ? selected : 'ascii'
    const requested = root.dataset.mascotAnimation
    const nextAnimation = animations.has(requested) ? requested : 'idle'
    speed = root.dataset.mascotAnimationSpeed ?? 100
    if (next === desired && desiredFile === file) {
      animation = nextAnimation
      actor?.setAnimation(animation)
      actor?.setSpeed(speed)
      return
    }
    desiredFile = file
    desired = next
    animation = nextAnimation
    const request = ++actorRequest
    clearTimeout(hideTimer)
    if (next === 'hidden') {
      // Freeze the outgoing visual under the fade. Removing its layer first
      // would let the default ASCII image flash through for one transition.
      clearTimeout(timer)
      cancelAnimationFrame(frame)
      frame = 0
      actor?.pause()
      hideTimer = setTimeout(() => {
        if (request !== actorRequest) return
        settle()
        removeActor()
      }, reduced.matches ? 0 : 330)
      return
    }
    settle()
    if (next === 'ascii') {
      removeActor()
      sync()
      return
    }
    if (actor && actorCharacter === next && next !== 'custom') {
      actor.setAnimation(animation)
      actor.setSpeed(speed)
      actor.resume()
      return
    }
    import('./home-mascot-actor.js')
      .then(module => module.createHomeActor({character:next, file, animation, speed, host:sprite, home, reduced}))
      .then(controller => {
        if (request !== actorRequest) {
          controller.dispose()
          return
        }
        actor?.dispose()
        actor = controller
        actorCharacter = next
        actor.setAnimation(animation)
        actor.setSpeed(speed)
        sprite.classList.add('home-actor-ready')
      })
      .catch(() => {
        if (request !== actorRequest) return
        // Keep the previous mascot (or the static ASCII silhouette) if the
        // device cannot render the newly selected model.
        actor?.resume()
      })
  }

  window.addEventListener('sintet:home-mascot', applyChoice)
  applyChoice()

  mascot.addEventListener('pointerenter', () => begin('turn'))
  play.addEventListener('pointerenter', () => begin('turn'))
  play.addEventListener('focus', () => {
    if (play.matches(':focus-visible')) begin('turn')
  })
  reduced.addEventListener('change', sync)
  document.addEventListener('visibilitychange', sync)
  const settingsObserver = new MutationObserver(() => { applyChoice(); sync() })
  settingsObserver.observe(root, {attributeFilter: ['data-studio-still', 'data-home-mascot', 'data-mascot-file', 'data-mascot-animation', 'data-mascot-animation-speed']})
  settingsObserver.observe(home, {attributeFilter: ['class']})
  const viewportObserver = new IntersectionObserver(sync)
  viewportObserver.observe(mascot)

  fetch(original.src).then(response => {
    if (!response.ok) throw new Error('Mascot artwork unavailable')
    return response.text()
  }).then(source => {
    const svg = new DOMParser().parseFromString(source, 'image/svg+xml')
    const corners = svg.documentElement.getAttribute('viewBox')?.split(/\s+/).map(Number)
    if (corners?.length !== 4 || !corners.every(Number.isFinite)) return
    const [left, top, width, height] = corners
    if (!(width > 0 && height > 0)) return
    const byRow = new Map()
    const selector = canonical ? 'g > use[data-glyph]' : 'text > tspan'
    for (const tag of svg.querySelectorAll(selector)) {
      const x = Number(tag.getAttribute('x'))
      const y = Number(tag.getAttribute('y'))
      const glyph = canonical ? tag.getAttribute('data-glyph') : tag.textContent
      if (canonical && !glyphPaths.has(glyph)) {
        const id = tag.getAttribute('href')?.slice(1)
        const d = id && svg.getElementById(id)?.getAttribute('d')
        const stroke = Number(tag.getAttribute('stroke-width'))
        if (!d || !Number.isFinite(stroke) || stroke <= 0) return
        glyphStroke = stroke
        glyphPaths.set(glyph, new Path2D(d))
      }
      const tone = tag.getAttribute('fill')
      if (!Number.isFinite(x) || !Number.isFinite(y) || !/^[#.\+@:*%=]$/.test(glyph) || !/^#[\da-f]{6}$/i.test(tone)) continue
      if (!byRow.has(y)) byRow.set(y, new Map())
      byRow.get(y).set(x, {glyph, tone})
    }
    const rows = []
    const pitch = 12
    const faceAxis = left + width * .514
    const faceRadius = width * .46
    const angle = x => Math.asin(clamp((x - faceAxis) / faceRadius, -1, 1))
    for (const [y, ink] of byRow) {
      const positions = [...ink.keys()]
      const first = Math.min(...positions)
      const last = Math.max(...positions)
      if (!(last > first)) continue
      const span = last - first
      const rowslot = []
      const apertures = []
      let open = null
      for (let x = first; x <= last; x += pitch) {
        const original = ink.get(x)
        // Only the two original eye voids become surface apertures. The open
        // contour of the P lower down is an actual cutout and remains stationary.
        const eye = !original && y >= 382 && y <= 490 && x >= 452 && x <= 656
        if (eye && open === null) open = x - pitch / 2
        if (!eye && open !== null) {
          apertures.push([angle(open), angle(x - pitch / 2)])
          open = null
        }
        let art = original
        if (!art) {
          for (let d = pitch; d <= span && !art; d += pitch) art = ink.get(x - d) || ink.get(x + d)
        }
        rowslot.push({x, art, rendered: !!original || eye})
      }
      const atlas = rowslot.map(slot => slot.art)
      const cells = rowslot.flatMap(({x, art, rendered}, i) => rendered ? [{
        x, art, longitude: Math.asin((x - first) * 2 / span - 1),
        faceLongitude: angle(x), edge: i < 2 || i > rowslot.length - 3,
      }] : [])
      if (cells.length) rows.push({y, atlas, cells, apertures})
    }
    if (!rows.length) return
    artwork = {left, top, width, height, rows}
    sync()
  }).catch(() => {
    // The original SVG remains visible if the motion art cannot be initialized.
  })
})()
