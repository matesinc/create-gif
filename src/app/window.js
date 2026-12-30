ObjC.import('Cocoa');
ObjC.import('WebKit');
function run(argv) {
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
  win.center;
  win.makeKeyAndOrderFront(null);
  app.finishLaunching;
  app.activateIgnoringOtherApps(true);
  while (win.isVisible || win.isMiniaturized) {
    const e = app.nextEventMatchingMaskUntilDateInModeDequeue($.NSEventMaskAny, $.NSDate.dateWithTimeIntervalSinceNow(0.25), $.NSDefaultRunLoopMode, true);
    if (!e.isNil()) app.sendEvent(e);
  }
}
