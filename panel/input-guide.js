// The status comes from this computer. No permission is granted here.
const $ = id => document.getElementById(id)

export function inputStep(s) {
  if (s.InputStatus === 'protected') {
    return ['Input paused', s.Mac ?
      'Unlock the Mac and click outside any password field. Control pauses during Secure Input.' :
      'Unlock Windows and finish any security prompt. Return to the normal desktop.']
  }
  if (!s.Mac) return ['Windows input is unavailable',
    'Keep the PC unlocked. Check access. If this persists, quit and reopen Glidepair on this PC.', 'Check access','permission']
  if (s.InputStatus === 'retry' || s.InputStatus === 'ready') {
    return ['Restart Mac input',
      'Both Mac permissions are available. Try again. If control stays off, quit and reopen Glidepair on the Mac.', 'Try again','permission']
  }
  if (s.InputStatus === 'monitoring') return ['Turn on Input Monitoring',
    'In System Settings, turn on Glidepair to detect movement at the screen edge. Choose Quit & Reopen if asked.', 'Open Input Monitoring','monitoring']
  return ['Turn on Accessibility',
    s.InputStatus === 'post' ? 'macOS still blocks mouse and keyboard control. Check the Glidepair entry under Accessibility.' :
    'The computers are linked. To move the pointer between them, turn on Glidepair in System Settings → Privacy & Security → Accessibility.', 'Open Accessibility','accessibility']
}

export function inputGuide(s, op, connected) {
  const visible = connected && s.Mac && !s.Ready && ['accessibility','monitoring'].includes(op)
  $('inputHelp').hidden = !visible
  if (!visible) return
  const monitor = op === 'monitoring'
  $('accessRow').classList.toggle('done',monitor)
  $('accessRow').classList.toggle('current',!monitor)
  $('monitorRow').classList.toggle('current',monitor)
  $('accessFlag').textContent = monitor ? 'Allowed' : 'Check this first'
  $('monitorFlag').textContent = monitor ? 'Allow now' : 'Next'
  $('accessTip').textContent = 'Switch on Glidepair in ' + (monitor ? 'Input Monitoring' : 'Accessibility') +
    '. Return to Desk. This page checks access automatically. If Glidepair is missing, request access below.'
}
