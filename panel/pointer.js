import { inputStep } from './input-guide.js'

const names = { edge:'Edge switching', local:'Local only', screens:'Screen clicks' }
const $ = id => document.getElementById(id)
const choices = [...document.querySelectorAll('[data-mode]')]

export function canTarget(s) {
  return Boolean(s.Online && s.Paired && s.Ready && s.Viewing && !s.Sharing && s.PointerCapable &&
    s.PointerMode === 'screens' && s.PeerMode === 'screens' &&
    s.Armed && s.OtherArmed && !s.Recovery && s.Mode === 'local')
}

export function edgeReady(s) {
  return Boolean(s.Online && s.Paired && s.Ready && s.PointerCapable && !s.Recovery &&
    s.PointerMode === 'edge' && s.PeerMode === 'edge' && s.Armed && s.OtherArmed)
}

function blocked(s, peer) {
  if (s.Recovery) return ['Recovery required',
    'Release all keys and mouse buttons. Unlock both computers and wait for input checks to finish. Allow control again when prompted.']
  if (!s.PointerCapable) return ['Update the ' + peer,
    'Use Check for updates on the ' + peer + '. Both computers need Glidepair 0.6.0 or later for remote input.']
}

// Both ends report pending and returning. Keep the marker on the last
// confirmed desktop until the transfer completes.
export function edgeTrip(s) {
  const transition = s.Mode === 'pending' || s.Mode === 'returning'
  const sourceHere = transition ? s.Origin : s.Mode !== 'receiving'
  const sourceMac = sourceHere === s.Mac
  const right = sourceMac === s.Left
  return {
    source:sourceMac ? 'Mac' : 'Windows PC',
    target:sourceMac ? 'Windows PC' : 'Mac',
    depart:right ? 'right' : 'left',
    back:right ? 'left' : 'right',
    activeMac:s.Mode === 'local' || s.Mode === 'pending' ? sourceMac : !sourceMac
  }
}

function handoff(s) {
  const {source,target,depart,back} = edgeTrip(s)
  const hold = 'The ' + source + ' pointer stays frozen'
  const goal = 'Touching the ' + back + ' edge keeps control on the ' + target + '. Push farther ' + back + ' with the same mouse to return.'
  switch (s.Mode) {
    case 'pending': return ['Switching to the ' + target, hold + ' while the ' + target + ' takes control. Press Esc to cancel.']
    case 'returning': return ['Returning to the ' + source, hold + ' until the ' + target + ' confirms the push past its ' + back + ' edge. Press Esc to stop.']
    case 'receiving': return ['Controlled by the ' + source, goal + ' Press Esc to stop.']
    case 'sending': return ['Controlling the ' + target, goal]
    case 'local': return ['Push past the ' + depart + ' edge',
      'Release all keys and mouse buttons. Touching the edge keeps control here. Push farther ' + depart + ' to switch to the ' + target + '. Push past its ' + back + ' edge to return.']
    default: return ['Waiting for local input', 'Press Esc to stop.']
  }
}

export function deskStep(s, peer) {
  const restricted = blocked(s, peer)
  if (restricted) return restricted
  if (s.PointerMode === 'local') return ['Local only',
    'Mouse and keyboard stay on their own computers. Choose Edge switching to cross between them.']
  if (!s.Ready) return inputStep(s)
  if (s.PointerMode === 'screens') return ['Edge switching is off',
    'Use Screens to approve a single click. Choose Edge switching here to move between displays.', 'Open Screens','show-screen']
  if (s.PointerMode !== 'edge') return ['Choose a pointer mode', 'Select Edge switching or Local only.']
  const same = s.PeerMode === 'edge'
  const instruction = same ? 'Select Allow control on the ' + peer + '.' :
    'On the ' + peer + ', choose Edge switching in Desk. Select Allow control there.'
  if (!s.Armed) return ['Allow mouse and keyboard control',
    'Allow the ' + peer + ' to control this desktop. ' +
    (same && s.OtherArmed ? 'The other computer is ready.' : instruction) + ' Press Esc to stop.', 'Allow control', 'arm']
  if (!same || !s.OtherArmed) return ['Waiting for the ' + peer, instruction]
  return handoff(s)
}

function screenStep(s, peer) {
  const restricted = blocked(s, peer)
  if (restricted) return restricted
  if (s.PointerMode !== 'screens') return ['View only',
    'Hovering never moves the remote pointer. To send one click, select Screen clicks on both computers. This turns off edge switching.']
  if (s.Sharing && s.Viewing) return ['View only', 'Stop sharing on this computer to click the other screen.']
  if (!s.Ready) return ['Input access required', 'Check input permissions in Desk.', 'Open Desk', 'show-desk']
  if (!s.Armed) return ['Allow a single click',
    'Allow one click on a shared screen. Each computer must approve. Hover, dragging and typing stay local.', 'Allow one click', 'arm']
  if (s.PeerMode !== 'screens') return ['Waiting for the ' + peer,
    'Open Screens on the ' + peer + '. Select Screen clicks and then Allow one click.']
  if (!s.OtherArmed) return ['Waiting for the ' + peer, 'Select Allow one click on the ' + peer + '.']
  if (!s.Viewing) return ['One click approved', s.Sharing ?
    'The ' + peer + ' can target a click on your shared screen. Press Esc to stop.' :
    'Share the screen that should receive the click.']
  if (s.Mode !== 'local') return ['View only', 'Wait for local control before targeting a click.']
  return ['One click approved', 'Select Target one click to freeze this view for up to 4 seconds. Click once on the image.']
}

function activity(s, local) {
  if (s.Recovery) return 'Recovery required'
  if (edgeReady(s)) {
    const {source,target} = edgeTrip(s)
    switch (s.Mode) {
      case 'sending':
      case 'receiving': return 'Pointer on ' + target + ' · ' + source + ' pointer frozen'
      case 'pending': return 'Switching to ' + target
      case 'returning': return 'Returning to ' + source
      case 'local': return 'Edge switching on · Pointer on ' + local
      default: return 'Control paused'
    }
  }
  if (s.Armed && s.PointerMode === 'screens') return 'One click allowed here'
  if (s.Armed) return 'Control allowed here'
  return 'View only'
}

export function pointerControls(s, page, connected, local, peer, changingMode) {
  const screen = page === 'screen'
  $('pointerModes').hidden = !connected || !(screen || page === 'desk')
  $('modeLabel').textContent = 'This ' + local
  for (const button of choices) {
    const mode = button.dataset.mode
    const selected = mode === s.PointerMode
    button.hidden = mode === 'screens' && !screen && !selected
    button.setAttribute('aria-pressed', String(selected))
    button.disabled = changingMode || (mode !== 'local' && (!s.PointerCapable || s.Recovery))
  }
  for (const id of ['next', 'screenNext']) {
    const action = $(id)
    if (changingMode || action.hasAttribute('data-mode-pending')) {
      action.disabled = changingMode
      action.toggleAttribute('data-mode-pending', changingMode)
    }
  }
  $('peerRole').textContent = peer
  $('peerChoice').textContent = s.PointerCapable ?
    (names[s.PeerMode] || 'Waiting') + (s.OtherArmed ? ' · Allowed' : '') : 'Update required'
  $('modePeer').classList.toggle('ready', s.OtherArmed && s.PointerMode === s.PeerMode)
  const showGrant = s.Armed && !(screen && s.PointerMode === 'screens')
  $('activity').hidden = !(s.Recovery || showGrant || s.Sharing)
  $('activity').classList.toggle('recovery', Boolean(s.Recovery))
  $('activity').classList.toggle('ready', !s.Sharing && edgeReady(s) && s.Mode === 'local')
  $('usage').textContent = activity(s, local)
  $('broadcast').textContent = s.Sharing ? 'Sharing the ' + local + ' screen' : ''
  const [title, help, button, op] = screenStep(s, peer)
  $('clickTitle').textContent = s.Viewing ? peer + ' · ' + title : title
  $('clickHelp').textContent = help
  $('screenNext').hidden = !button
  $('screenNext').textContent = button || ''
  $('screenNext').dataset.op = op || ''
}
