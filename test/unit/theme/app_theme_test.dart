import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/theme/app_theme.dart';

void main() {
  test('light theme uses the neutral surface tokens and a flat card', () {
    final theme = AppTheme.light;

    expect(theme.scaffoldBackgroundColor, const Color(0xFFF7F8FA));
    expect(theme.colorScheme.surface, const Color(0xFFFFFFFF));
    expect(theme.cardTheme.elevation, 0);
    expect(theme.cardTheme.color, const Color(0xFFFFFFFF));

    final shape = theme.cardTheme.shape as RoundedRectangleBorder;
    final borderRadius = shape.borderRadius as BorderRadius;
    expect(borderRadius.topLeft.x, AppRadius.md);
  });

  test('text scale only exposes the four allowed sizes', () {
    final text = AppTheme.light.textTheme;
    final sizes = <double?>{
      text.titleLarge?.fontSize,
      text.titleMedium?.fontSize,
      text.bodyMedium?.fontSize,
      text.bodySmall?.fontSize,
    };
    expect(sizes, {20.0, 16.0, 14.0, 12.0});
  });
}
