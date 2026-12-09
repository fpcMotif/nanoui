//! A `Window`'s NSWindowDelegate: AppKit's notifications about the window.
const objc = @import("objc.zig");
const Window = @import("window.zig").Window;
const Surface = @import("ui/surface.zig").Surface;

/// `will_close` stays with `Window`, which owns its teardown.
pub fn class(will_close: *const anyopaque) objc.Class {
    return objc.defineClass(.{
        .name = "NanoUIWindowDelegate",
        .protocols = &.{"NSWindowDelegate"},
        .methods = &.{
            .{ .name = "windowWillClose:", .imp = will_close, .types = "v@:@" },
            .{ .name = "windowDidChangeOcclusionState:", .imp = &occlusionChanged, .types = "v@:@" },
            .{ .name = "windowDidChangeScreen:", .imp = &screenChanged, .types = "v@:@" },
            .{ .name = "windowDidResize:", .imp = &didResize, .types = "v@:@" },
            .{ .name = "windowDidMove:", .imp = &didMove, .types = "v@:@" },
            .{ .name = "windowWillEnterFullScreen:", .imp = &willFullScreen, .types = "v@:@" },
            .{ .name = "windowDidEnterFullScreen:", .imp = &fullScreenChanged, .types = "v@:@" },
            .{ .name = "windowWillExitFullScreen:", .imp = &willFullScreen, .types = "v@:@" },
            .{ .name = "windowDidExitFullScreen:", .imp = &fullScreenChanged, .types = "v@:@" },
            .{ .name = "windowDidBecomeKey:", .imp = &keyChanged, .types = "v@:@" },
            .{ .name = "windowDidResignKey:", .imp = &keyChanged, .types = "v@:@" },
            .{ .name = "windowShouldClose:", .imp = &shouldClose, .types = "c@:@" },
            .{ .name = "lightsMoved:", .imp = &lightsMoved, .types = "v@:@" },
        },
    });
}

fn occlusionChanged(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.surface) |s| s.occlusionChanged();
    if (objc.msg(objc.NSUInteger, w.nswindow, "occlusionState", .{}) & 2 == 0) w.app.wentAway();
}

fn screenChanged(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.surface) |s| s.screenChanged();
}

/// The title bar's views moved, or are about to be left where AppKit put them.
fn lightsMoved(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    const l = if (w.lights) |*l| l else return;
    if (l.placing or l.pending) return;
    l.pending = true;
    l.place(w.nswindow);
    // Frame notifications can arrive halfway through AppKit's layout; its
    // remaining writes can undo the synchronous placement of the last button.
    // Retain the delegate, not Window: teardown clears its Zig pointer.
    _ = objc.retain(self_obj);
    objc.dispatchMain(self_obj, finishLightsLayout);
}

fn finishLightsLayout(ctx: ?*anyopaque) callconv(.c) void {
    const delegate: objc.Object = @ptrCast(ctx orelse return);
    defer objc.release(delegate);
    const w = objc.getZig(Window, delegate) orelse return;
    if (w.lights) |*l| {
        l.pending = false;
        l.place(w.nswindow);
    }
}

fn didResize(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.lights) |*l| l.place(w.nswindow);
    if (w.on_resize) |cb| cb.func(cb.ctx, w);
}

fn didMove(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.on_move) |cb| cb.func(cb.ctx, w);
}

fn willFullScreen(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.surface) |s| {
        s.updateGeometry();
        s.frame();
    }
}

fn fullScreenChanged(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.on_fullscreen) |cb| cb.func(cb.ctx, w);
    const w2 = objc.getZig(Window, self_obj) orelse return;
    if (w2.lights) |*l| l.place(w2.nswindow);
    if (w2.surface) |s| {
        s.updateGeometry();
        s.frame();
    }
}

fn keyChanged(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) void {
    const w = objc.getZig(Window, self_obj) orelse return;
    if (w.lights) |*l| l.place(w.nswindow);
    if (w.title_bar == .popover and !w.isFocused()) {
        w.hide();
        w.resigned_at = CACurrentMediaTime();
    }
    if (w.on_key) |cb| cb.func(cb.ctx, w);
    const w2 = objc.getZig(Window, self_obj) orelse return;
    const s = w2.surface orelse return;
    const tok = s.token();
    @import("ui/surface_keys.zig").keyWindowChanged(s, w2.isFocused());
    if (!Surface.alive(tok)) return;
    if (s.visible()) s.requestFrame() else s.frame();
}

fn shouldClose(self_obj: objc.Object, _: objc.SEL, _: objc.Object) callconv(.c) objc.BOOL {
    const w = objc.getZig(Window, self_obj) orelse return objc.YES;
    const ask = w.should_close orelse return objc.YES;
    return if (ask.func(ask.ctx, w)) objc.YES else objc.NO;
}

extern "c" fn CACurrentMediaTime() f64;
