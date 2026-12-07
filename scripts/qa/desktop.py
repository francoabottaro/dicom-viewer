"""Owned X11 windows, bounded waits and a fresh scale-1 viewer profile for QA."""
import ctypes
import ctypes.util
import os
from pathlib import Path
import subprocess
import time


def run(*command):
    return subprocess.check_output([str(c) for c in command], text=True, stderr=subprocess.DEVNULL, timeout=5)


def geometry(window):
    values = dict(line.split('=', 1) for line in run('xdotool', 'getwindowgeometry', '--shell', window).splitlines())
    return int(values['WIDTH']), int(values['HEIGHT'])


def wait_for(check, process=None, description='GUI state', seconds=30, interval=.05):
    stop = time.monotonic() + seconds
    while time.monotonic() < stop:
        if process is not None and process.poll() is not None:
            raise RuntimeError(f'Viewer exited during {description}: {process.returncode}')
        result = check()
        if result:
            return result
        time.sleep(interval)
    raise TimeoutError(description)


def viewer_windows():
    # Only called on a private QA display. A loaded study changes the window title.
    found = subprocess.run(['xdotool', 'search', '--onlyvisible', '--maxdepth', '2', '--name', '.+'],
                           capture_output=True, text=True, timeout=5)
    if found.returncode not in (0, 1):
        raise RuntimeError(found.stderr)
    return set(found.stdout.split())


def related(pid, parent):
    while pid > 1:
        if pid == parent:
            return True
        try:
            text = Path(f'/proc/{pid}/status').read_text()
            pid = int(next(line.split()[1] for line in text.splitlines() if line.startswith('PPid:')))
        except (OSError, StopIteration):
            break
    return False


def find_window(process, previous, wine=False):
    def visible():
        fresh = viewer_windows() - previous
        owned = []
        for wid in fresh:
            try:
                if related(int(run('xdotool', 'getwindowpid', wid).strip()), process.pid):
                    owned.append(wid)
            except subprocess.SubprocessError:
                continue
        if len(owned) == 1:
            return owned[0]
        # Wine can expose a Windows PID. Only one newly created window on an
        # otherwise private display is accepted; never attach by title alone.
        if wine and not previous and len(fresh) == 1:
            return next(iter(fresh))
        if len(owned) > 1 or (wine and len(fresh) > 1):
            raise RuntimeError('Ambiguous viewer windows on the QA display')
        return None
    return wait_for(visible, process, 'owned viewer window')


def focus(window):
    run('xdotool', 'windowfocus', window)


def key(window, *keys):
    focus(window)
    run('xdotool', 'key', '--clearmodifiers', *keys)


def click(window, x, y):
    focus(window)
    run('xdotool', 'mousemove', '--window', window, x, y, 'click', '1')


def search(window, text):
    # Fresh viewer profile, scale=1. This is the single calibrated search point;
    # all callers subsequently verify pixels instead of trusting the click.
    click(window, 106, 109)
    key(window, 'ctrl+a')
    run('xdotool', 'type', '--clearmodifiers', '--delay', '0', '--', text)


def open_folder(window, path, verified=False):
    width, height = geometry(window)
    key(window, 'ctrl+shift+o')
    time.sleep(.3)
    if verified:
        # Wine's initial asynchronous directory load can replace typed text.
        # A trailing /. is removed only when the requested load completes.
        # Read the owned private display's clipboard to confirm that callback.
        import ntpath
        canonical = ntpath.normpath(path)
        last_submit = 0
        def loaded():
            nonlocal last_submit
            click(window, width // 2 - 150, (height - 400) // 2 + 89)
            key(window, 'ctrl+a', 'ctrl+c')
            try:
                actual = run('xclip', '-selection', 'clipboard', '-o').strip()
            except subprocess.SubprocessError:
                actual = ''
            if actual == canonical:
                return True
            if time.monotonic()-last_submit >= 1:
                run('xdotool', 'type', '--clearmodifiers', '--delay', '0', '--', path+'/.')
                key(window,'Return')
                last_submit=time.monotonic()
            return False
        wait_for(loaded,description='requested Wine picker directory',seconds=30,interval=.1)
    else:
        click(window, width // 2 - 150, (height - 400) // 2 + 89)
        key(window, 'ctrl+a')
        run('xdotool', 'type', '--clearmodifiers', '--delay', '0', '--', path)
        key(window, 'Return')
        time.sleep(.3)
    click(window, width // 2 + 273, height // 2 + 172)
    wait_for(lambda: geometry(window)[0] >= 960, description='viewer after folder selection')


def welcome_size(size):
    # Recognize the current launcher and earlier distributions. Other sizes are
    # reported explicitly; they are not misclassified as a clinical desktop.
    return size in ((674, 462), (680, 470), (820, 460), (800, 600), (780, 440))


def close_window(window):
    """Send WM_DELETE_WINDOW using the OS X11 library, without requiring a WM."""
    if window is None:
        return
    class Data(ctypes.Union):
        _fields_ = [('b', ctypes.c_char * 20), ('s', ctypes.c_short * 10), ('l', ctypes.c_long * 5)]
    class ClientMessage(ctypes.Structure):
        _fields_ = [('type', ctypes.c_int), ('serial', ctypes.c_ulong), ('send_event', ctypes.c_int),
                    ('display', ctypes.c_void_p), ('window', ctypes.c_ulong), ('message_type', ctypes.c_ulong),
                    ('format', ctypes.c_int), ('data', Data)]
    class Event(ctypes.Union):
        _fields_ = [('client', ClientMessage), ('pad', ctypes.c_long * 24)]
    lib = ctypes.CDLL(ctypes.util.find_library('X11'))
    lib.XOpenDisplay.argtypes, lib.XOpenDisplay.restype = [ctypes.c_char_p], ctypes.c_void_p
    lib.XInternAtom.argtypes, lib.XInternAtom.restype = [ctypes.c_void_p, ctypes.c_char_p, ctypes.c_int], ctypes.c_ulong
    lib.XSendEvent.argtypes = [ctypes.c_void_p, ctypes.c_ulong, ctypes.c_int, ctypes.c_long, ctypes.POINTER(Event)]
    lib.XFlush.argtypes = lib.XCloseDisplay.argtypes = [ctypes.c_void_p]
    display = lib.XOpenDisplay(None)
    if not display:
        return
    try:
        event = Event()
        event.client.type, event.client.send_event = 33, 1
        event.client.display, event.client.window = display, int(window)
        event.client.message_type = lib.XInternAtom(display, b'WM_PROTOCOLS', 0)
        event.client.format = 32
        event.client.data.l[0] = lib.XInternAtom(display, b'WM_DELETE_WINDOW', 0)
        lib.XSendEvent(display, int(window), 0, 0, ctypes.byref(event))
        lib.XFlush(display)
    finally:
        lib.XCloseDisplay(display)


def stop(process, window=None):
    try:
        if process.poll() is None:
            close_window(window)
            try:
                process.wait(timeout=3)
            except subprocess.TimeoutExpired:
                process.terminate()
                try:
                    process.wait(timeout=2)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait(timeout=2)
    finally:
        if process.poll() is None:
            process.kill()
            process.wait(timeout=2)
