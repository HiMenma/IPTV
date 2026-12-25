import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/providers/theme_provider.dart';
import 'package:iptv_player/theme/app_theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('restores legacy theme_mode index and defaults to Soft Dark', () async {
    SharedPreferences.setMockInitialValues({
      'theme_mode': ThemeMode.dark.index,
    });
    final prefs = await SharedPreferences.getInstance();
    final provider = ThemeProvider(prefs: prefs);
    addTearDown(provider.dispose);

    await Future<void>.delayed(Duration.zero);

    expect(provider.themeMode, ThemeMode.dark);
    expect(provider.useSoftDark, isTrue);
    expect(provider.darkTheme.scaffoldBackgroundColor, const Color(0xFF222226));
  });

  test('persists standard Dark selection without changing theme_mode format',
      () async {
    SharedPreferences.setMockInitialValues({});
    final prefs = await SharedPreferences.getInstance();
    final provider = ThemeProvider(prefs: prefs);
    addTearDown(provider.dispose);

    provider.setThemeMode(ThemeMode.dark);
    provider.setDarkVariant(softDark: false);
    await Future<void>.delayed(Duration.zero);

    expect(prefs.getInt('theme_mode'), ThemeMode.dark.index);
    expect(prefs.getBool('dark_palette_soft'), isFalse);
    expect(provider.darkTheme.scaffoldBackgroundColor, const Color(0xFF1A1A1E));
    expect(provider.softDarkTheme.scaffoldBackgroundColor,
        const Color(0xFF222226));
  });

  test('popover uses one translucent layer and motion stays non-bouncy', () {
    expect(AlmaPalette.light.popoverSurface.a, closeTo(0.94, 0.01));
    expect(AlmaPalette.softDark.popoverSurface.a, closeTo(0.96, 0.01));
    expect(AppMotion.enter.inMilliseconds, inInclusiveRange(180, 400));
    expect(AppMotion.press.inMilliseconds, inInclusiveRange(180, 400));
    expect(AppMotion.snappy.inMilliseconds, inInclusiveRange(180, 400));
    expect(AppMotion.settle.inMilliseconds, inInclusiveRange(180, 400));
  });
}
