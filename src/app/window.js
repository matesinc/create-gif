ObjC.import('Cocoa');
ObjC.import('WebKit');
function run(argv) {
  $.NSProcessInfo.processInfo.processName = $('Create GIF');
  const app = $.NSApplication.sharedApplication;
  app.setActivationPolicy($.NSApplicationActivationPolicyRegular);
  const rect = $.NSMakeRect(0, 0, 940, 700);
  const win = $.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer(rect,
    $.NSWindowStyleMaskTitled | $.NSWindowStyleMaskClosable | $.NSWindowStyleMaskMiniaturizable | $.NSWindowStyleMaskResizable,
    $.NSBackingStoreBuffered, false);
  win.releasedWhenClosed = false;
  win.title = $('Create GIF');
  win.minSize = $.NSMakeSize(720, 560);
  const view = $.WKWebView.alloc.initWithFrameConfiguration(rect, $.WKWebViewConfiguration.alloc.init);
  view.autoresizingMask = $.NSViewWidthSizable | $.NSViewHeightSizable;
  win.contentView = view;
  view.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString($(argv[0]))));
  const front = () => {
    app.activateIgnoringOtherApps(true);
    win.makeKeyAndOrderFront(null);
    win.makeFirstResponder(view);
  };
  ObjC.registerSubclass({
    name: 'CreateGIFDelegate',
    protocols: ['NSApplicationDelegate', 'NSWindowDelegate'],
    methods: {
      'applicationDidFinishLaunching:': { types: ['void', ['id']], implementation: front },
      'applicationShouldTerminateAfterLastWindowClosed:': { types: ['bool', ['id']], implementation: () => true },
      'windowWillClose:': { types: ['void', ['id']], implementation: () => app.terminate(null) },
    },
  });
  const delegate = $.CreateGIFDelegate.alloc.init;
  app.delegate = delegate;
  win.delegate = delegate;
  app.applicationIconImage = $.NSWorkspace.sharedWorkspace.iconForFileType($('gif'));
  // a small menu, so that cmd-C, cmd-V, cmd-W and cmd-Q work
  const bar = $.NSMenu.alloc.init, item = $.NSMenuItem.alloc.init, menu = $.NSMenu.alloc.initWithTitle($('Create GIF'));
  [['Cut', 'cut:', 'x'], ['Copy', 'copy:', 'c'], ['Paste', 'paste:', 'v'], ['Select All', 'selectAll:', 'a'], ['Close', 'performClose:', 'w'], ['Quit Create GIF', 'terminate:', 'q']]
    .forEach(m => menu.addItemWithTitleActionKeyEquivalent($(m[0]), m[1], $(m[2])));
  bar.addItem(item);
  item.submenu = menu;
  app.mainMenu = bar;
  win.center;
  front();
  app.run;
}
