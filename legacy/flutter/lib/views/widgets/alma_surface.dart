import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';

class AlmaSurface extends StatelessWidget {
  final Widget child;
  final VoidCallback? onTap;
  final VoidCallback? onLongPress;
  final bool selected;
  final double radius;
  final Color? color;
  final Color? borderColor;
  final EdgeInsetsGeometry padding;
  final EdgeInsetsGeometry margin;
  final bool elevated;

  const AlmaSurface({
    super.key,
    required this.child,
    this.onTap,
    this.onLongPress,
    this.selected = false,
    this.radius = AppRadius.card,
    this.color,
    this.borderColor,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.elevated = true,
  });

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final background =
        selected ? palette.sidebarAccent : (color ?? palette.card);
    final effectiveBorder = borderColor ??
        (selected
            ? palette.foreground.withValues(alpha: 0.14)
            : (palette.isLight ? palette.border : palette.cardEdge));
    final canTap = onTap != null || onLongPress != null;

    final surface = Material(
      color: Colors.transparent,
      child: Ink(
        decoration: BoxDecoration(
          color: background,
          borderRadius: BorderRadius.circular(radius),
          border: Border.all(
            color: effectiveBorder,
            width: 1,
          ),
          boxShadow: elevated ? palette.cardShadows : null,
        ),
        child: InkWell(
          onTap: onTap,
          onLongPress: onLongPress,
          borderRadius: BorderRadius.circular(radius),
          splashFactory: NoSplash.splashFactory,
          overlayColor: WidgetStateProperty.resolveWith((states) {
            if (states.contains(WidgetState.pressed)) {
              return palette.foreground.withValues(alpha: 0.06);
            }
            if (states.contains(WidgetState.hovered) ||
                states.contains(WidgetState.focused)) {
              return palette.muted;
            }
            return null;
          }),
          child: Padding(padding: padding, child: child),
        ),
      ),
    );

    return Padding(
      padding: margin,
      child: _PressScale(
        enabled: canTap,
        child: surface,
      ),
    );
  }
}

class _PressScale extends StatefulWidget {
  final Widget child;
  final bool enabled;

  const _PressScale({required this.child, required this.enabled});

  @override
  State<_PressScale> createState() => _PressScaleState();
}

class _PressScaleState extends State<_PressScale> {
  bool _pressed = false;

  void _setPressed(bool value) {
    if (!widget.enabled || _pressed == value) return;
    setState(() => _pressed = value);
  }

  @override
  Widget build(BuildContext context) {
    final disableAnimations = MediaQuery.disableAnimationsOf(context);
    return Listener(
      behavior: HitTestBehavior.translucent,
      onPointerDown: (_) => _setPressed(true),
      onPointerUp: (_) => _setPressed(false),
      onPointerCancel: (_) => _setPressed(false),
      child: AnimatedScale(
        scale: _pressed && !disableAnimations ? 0.99 : 1.0,
        duration: AppMotion.resolve(context, AppMotion.press),
        curve: AppMotion.pressCurve,
        child: widget.child,
      ),
    );
  }
}
