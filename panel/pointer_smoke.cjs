// Run with Node and Playwright. All traffic is intercepted before the network.
// No app, session token, live screen, clipboard or desktop input is needed.
const assert = require('node:assert/strict')
const path = require('node:path')
const engine = require('playwright')[process.env.PLAYWRIGHT_ENGINE || 'chromium']
const base = 'http://127.0.0.1:51983/'

async function exercise(browser) {
  const p = await browser.newPage({viewport:{width:1080,height:980}})
  p.setDefaultTimeout(3000)
  const $ = selector => p.locator(selector)
  const wait = (selector, text) => $(selector).filter({hasText:text}).waitFor()
  const click = selector => $(selector).click()
  const spy = [], actions = [], errors = []
  const mac = {X:0,Y:0,W:1312,H:848,Scale:200,Primary:true,ID:'primary'}
  const pc = {X:0,Y:0,W:2560,H:1600,Scale:150,Primary:true,ID:'pc'}
  const s = {
    Mac:true, Paired:true, Online:true, Ready:true, Mode:'local', Left:false,
    Addr:'192.168.1.2', Displays:[mac], Other:[pc], PointerCapable:true,
    PointerMode:'edge', PeerMode:'local', Armed:false, OtherArmed:false,
    Update:{Current:'0.6.1',Automatic:true,Phase:'idle'}
  }
  let count = 0, verified = true, reject = false
  p.on('pageerror', err => errors.push(err.message))
  await p.route('**/*', route => {
    const req = route.request()
    if (!req.url().startsWith(base)) { errors.push(req.url()); return route.abort() }
    const file = new URL(req.url()).pathname.slice(1) || 'index.html'
    if (['state','action','frame','point'].includes(file)) assert.equal(req.headers()['x-edge'], 'fixture')
    if (file === 'state') return route.fulfill({json:s})
    if (file === 'action') {
      const a = req.postDataJSON()
      actions.push(a)
      if (a.Op === 'mode') {
        s.PointerMode = a.Value
        s.Armed = s.OtherArmed = false
      }
      if (a.Op === 'arm') { assert.equal(a.Value,s.PointerMode); s.Armed = true }
      if (a.Op === 'stop') s.Armed = s.OtherArmed = s.Sharing = s.Viewing = false
      return route.fulfill({status:204})
    }
    if (file === 'frame') {
      count++
      const headers = verified ? {'X-Glidepair-Frame':'unchanged-screen'} : {}
      return route.fulfill({path:path.join(__dirname,'icon.png'), headers})
    }
    if (file === 'point') {
      if (reject) return route.fulfill({status:400, body:'Screen changed. Select a fresh target.'})
      spy.push(req.postDataJSON())
      return route.fulfill({status:204})
    }
    if (!/^[\w-]+\.(html|css|js|png)$/.test(file)) return route.abort()
    return route.fulfill({path:path.join(__dirname,file)})
  })
  async function change(fields) {
    Object.assign(s, fields)
    await p.evaluate(() => document.dispatchEvent(new Event('visibilitychange')))
  }
  async function fit(width) {
    await p.setViewportSize({width,height:960})
    await p.waitForTimeout(80)
    assert.ok(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'overflow at '+width)
  }
  await p.goto(base+'#fixture')
  await wait('#next','Allow control')
  await wait('#updateVersion','v0.6.1')
  await click('#next')
  await wait('#guide','choose Edge switching')
  assert.equal(await $('.selectedEdge').count(),0)
  await change({PeerMode:'edge',OtherArmed:true})
  await wait('#title','left edge')
  await wait('#mac .edgeHint','Left edge')
  await wait('#pc .edgeHint','Right edge')
  assert.equal(await $('.selectedEdge').count(),2)
  assert.equal(await $('.destination').count(),1)
  await change({Displays:[{...mac,Y:-848,Primary:false,ID:'HDMI'},mac]})
  await wait('#mac .edgeHint','Primary')
  await change({Displays:[mac,{...mac,X:-1312,Primary:false,ID:'HDMI'}]})
  await wait('#mac .edgeHint','Display 2')
  // Both panels must identify the same owner, even during a transition.
  for (const left of [false,true]) {
    for (const macSource of [true,false]) {
      const source = macSource ? 'Mac' : 'Windows PC'
      const target = macSource ? 'Windows PC' : 'Mac'
      const sourceID = macSource ? '#mac' : '#pc'
      const targetID = macSource ? '#pc' : '#mac'
      const depart = macSource === left ? 'right' : 'left'
      const back = depart === 'left' ? 'right' : 'left'
      for (const origin of [true,false]) {
        const here = origin === macSource
        await change({Mac:here, Left:left, Displays:here?[mac]:[pc], Other:here?[pc]:[mac],
          Origin:false,Mode:'local'})
        await wait('#title','Push past the '+(origin ? depart : back)+' edge')
        await wait('#guide','Touching the edge keeps control here')
        await wait('#guide','Push farther '+(origin ? depart : back)+' to switch')
        await wait('#guide','Push past its '+(origin ? back : depart)+' edge to return')
        await change({Origin:origin,Mode:'pending'})
        await wait('#title','Switching to the '+target)
        await wait('#guide',source+' pointer stays frozen')
        await $(sourceID+'.destination').waitFor()
        await change({Mode:origin ? 'sending':'receiving'})
        await wait('#usage','Pointer on '+target+' · '+source+' pointer frozen')
        await wait('#guide','Touching the '+back+' edge keeps control on the '+target)
        await wait('#guide','Push farther '+back+' with the same mouse to return')
        await $(targetID+'.destination').waitFor()
        assert.equal(await $('.destination').count(),1)
        assert.ok(await $('[data-mode=local]').isEnabled())
        if (origin && !left) for (const w of [420,320,1080]) await fit(w)
        await change({Mode:'returning'})
        await wait('#title','Returning to the '+source)
        await wait('#guide',target+' confirms the push past its '+back+' edge')
        await $(targetID+'.destination').waitFor()
      }
    }
  }
  await change({Mac:true,Left:false,Displays:[mac],Other:[pc],Mode:'local',Origin:false})
  await wait('#title','left edge')
  await click('[data-mode=local]')
  await wait('#title','Local only')
  assert.equal(await $('#next').isVisible(),false)
  await change({Recovery:true})
  await wait('#title','Recovery required')
  assert.ok(await $('[data-mode=edge]').isDisabled())
  await change({Recovery:false,PointerCapable:false})
  await wait('#title','Update the Windows')
  await change({Mac:false,Displays:[pc],Other:[mac]})
  await wait('#title','Update the Mac')
  assert.ok(await $('[data-mode=edge]').isDisabled())
  await change({PointerCapable:true,Mac:false,Displays:[pc],Other:[mac],PointerMode:'edge',Armed:true,OtherArmed:true})
  await wait('#title','right edge')
  for (const w of [740,420,320,1080]) await fit(w)
  await click('[data-page=screen]')
  await wait('#clickTitle','View only')
  assert.equal(s.PointerMode,'edge')
  await change({Viewing:true})
  await $('#frame').waitFor()
  const point = async () => {
    await $('#frame').scrollIntoViewIfNeeded()
    const r = await $('#frame').boundingBox()
    return [r.x + r.width*.5,r.y + r.height*.5]
  }
  await p.mouse.click(...await point())
  assert.equal(spy.length,0)
  await click('[data-mode=screens]')
  await wait('#screenNext','Allow one click')
  assert.deepEqual(actions.at(-1), {Op:'mode',Value:'screens'})
  await click('#screenNext')
  await wait('#clickHelp','Open Screens')
  await change({PeerMode:'screens',OtherArmed:true,Sharing:true})
  await wait('#clickHelp','Stop sharing')
  assert.ok(await $('#target').isHidden())
  verified=false
  await change({Sharing:false})
  await $('#target').waitFor()
  assert.ok(await $('#target').isDisabled())
  verified=true
  await $('#target:enabled').waitFor()
  for (const w of [740,420,320,1080]) await fit(w)
  const arm = async () => {
    await click('#target')
    await $('#frame.interactive').waitFor()
    await wait('#target','Cancel targeting')
  }
  const off = () => $('#frame.interactive').waitFor({state:'detached'})
  // A still screen can return the same token for many fresh frames.
  await p.waitForTimeout(4100)
  await arm()
  await p.mouse.click(...await point(), {button:'right'})
  await off()
  await arm()
  const [x,y] = await point()
  await p.mouse.move(x,y)
  await p.mouse.down()
  await p.mouse.move(x+36,y+15)
  await p.mouse.move(x,y)
  await p.mouse.up()
  await off()
  await arm()
  await p.evaluate(() => window.dispatchEvent(new Event('blur')))
  await off()
  await arm()
  await p.mouse.move(...await point())
  await p.mouse.down()
  await $('#frame').evaluate(el => el.dispatchEvent(new PointerEvent('lostpointercapture')))
  await p.mouse.up()
  await off()
  await arm()
  await change({OtherArmed:false})
  await off()
  await change({OtherArmed:true})
  await arm()
  await p.waitForTimeout(4100)
  await off()
  assert.equal(spy.length,0)
  reject = true
  await arm()
  await p.mouse.click(...await point())
  await wait('#error', 'Screen changed')
  assert.equal(spy.length,0)
  assert.equal(s.Viewing,true)
  reject = false
  await arm()
  const frozen = count
  await p.waitForTimeout(320)
  assert.equal(count, frozen)
  await p.mouse.click(...await point())
  await wait('#frameStatus','Check the click result')
  await p.mouse.click(...await point())
  assert.ok(await $('#target').isHidden())
  assert.equal(spy.length,1)
  assert.deepEqual(Object.keys(spy[0]).sort(), ['Frame','X','Y'])
  assert.equal(spy[0].Frame,'unchanged-screen')
  assert.ok(Math.abs(spy[0].X-5000)<80 && Math.abs(spy[0].Y-5000)<80)
  await change({Armed:false,OtherArmed:false})
  await wait('#screenNext','Allow one click')
  await p.keyboard.press('Escape')
  await p.waitForTimeout(150)
  assert.equal(actions.at(-1).Op,'stop')
  assert.equal(s.PointerMode,'screens')
  assert.deepEqual(errors,[])
  console.log('PASS · pointer modes, map, permissions, click boundaries, desktop and mobile')
}

async function main() {
  const browser = await engine.launch({headless:false, executablePath:process.env.PLAYWRIGHT_EXECUTABLE_PATH})
  try { await exercise(browser) } finally { await browser.close() }
}

main().catch(err => { console.error(err); process.exitCode=1 })
