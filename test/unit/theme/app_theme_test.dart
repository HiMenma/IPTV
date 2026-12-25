import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/theme/app_theme.dart';

void main() {
  test('light theme uses the official zero-hue Alma surface tokens', () {
    final theme = AppTheme.light;
    final palette = theme.extension<AlmaPalette>()!;

    expect(theme.scaffoldBackgroundColor, const Color(0xFFF4F4F6));
    expect(theme.colorScheme.surface, const Color(0xFFF4F4F6));
    expect(theme.colorScheme.primary, const Color(0xFF45474E));
    expect(theme.colorScheme.error, const Color(0xFFD64545));
    expect(theme.cardTheme.elevation, 0);
    expect(theme.cardTheme.color, const Color(0xFFFFFFFF));
    expect(palette.mutedForeground, const Color(0xFF85858D));
    expect(palette.success, const Color(0xFF62846D));

    final shape = theme.cardTheme.shape as RoundedRectangleBorder;
    final borderRadius = shape.borderRadius as BorderRadius;
    expect(borderRadius.topLeft.x, AppRadius.card);
    expect(shape.side.color, palette.border);
  });

  test('dark and soft dark palettes match the documented steps', () {
    final dark = AppTheme.dark.extension<AlmaPalette>()!;
    final soft = AppTheme.softDark.extension<AlmaPalette>()!;

    expect(dark.background, const Color(0xFF1A1A1E));
    expect(dark.foreground, const Color(0xFFEDEDF1));
    expect(dark.primary, const Color(0xFFC6C8CE));
    expect(dark.card, const Color(0xFF232327));
    expect(dark.destructive, const Color(0xFFF28B82));
    expect(dark.cardShadows, isNotEmpty);

    expect(soft.background, const Color(0xFF222226));
    expect(soft.foreground, const Color(0xFFE2E2E7));
    expect(soft.card, const Color(0xFF2A2A2F));
    expect(soft.popover, const Color(0xFF2D2D33));
    expect(soft.secondary, const Color(0xFF34343A));
    expect(soft.mutedForeground, const Color(0xFF96969F));
    expect(soft.accent, const Color(0xFF3C3C43));
    expect(soft.border, const Color(0xFF3A3A41));
    expect(soft.scrollbar, const Color(0xFF5C5C66));
    expect(soft.codeBlockBg, const Color(0xFF26262B));
    expect(soft.success, const Color(0xFF8DB19A));
    expect(soft.cardShadows, isNotEmpty);
  });

  test('text scale only exposes the four compact Alma sizes', () {
    final text = AppTheme.light.textTheme;
    final sizes = <double?>{
      for (final style in [
        text.displayLarge,
        text.displayMedium,
        text.displaySmall,
        text.headlineLarge,
        text.headlineMedium,
        text.headlineSmall,
        text.titleLarge,
        text.titleMedium,
        text.titleSmall,
        text.bodyLarge,
        text.bodyMedium,
        text.bodySmall,
        text.labelLarge,
        text.labelMedium,
        text.labelSmall,
      ])
        style?.fontSize,
    };
    expect(sizes, {11.0, 11.5, 12.5, 13.0});
  });

  test('radius tokens stay inside the 6-12 geometry scale', () {
    final radii = <double>{
      AppRadius.base,
      AppRadius.row,
      AppRadius.md,
      AppRadius.pop,
      AppRadius.card,
    };
    expect(radii, {6.0, 7.0, 10.0, 11.0, 12.0});
  });
}
