import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../theme/app_theme.dart';

class ThemeProvider extends ChangeNotifier {
  ThemeMode _themeMode = ThemeMode.system;
  bool _useSoftDark = true;
  final SharedPreferences? _prefs;

  ThemeProvider({SharedPreferences? prefs}) : _prefs = prefs {
    _loadThemeMode();
  }

  ThemeMode get themeMode => _themeMode;
  bool get useSoftDark => _useSoftDark;

  void setThemeMode(ThemeMode mode) {
    _themeMode = mode;
    _saveThemeMode(mode);
    notifyListeners();
  }

  void setDarkVariant({required bool softDark}) {
    if (_useSoftDark == softDark) return;
    _useSoftDark = softDark;
    _saveSoftDark(softDark);
    notifyListeners();
  }

  Future<void> _loadThemeMode() async {
    final prefs = _prefs ?? await SharedPreferences.getInstance();
    final modeIndex = prefs.getInt('theme_mode');
    if (modeIndex != null) {
      _themeMode = ThemeMode.values[modeIndex];
    }
    _useSoftDark = prefs.getBool('dark_palette_soft') ?? true;
    notifyListeners();
  }

  Future<void> _saveThemeMode(ThemeMode mode) async {
    final prefs = _prefs ?? await SharedPreferences.getInstance();
    await prefs.setInt('theme_mode', mode.index);
  }

  Future<void> _saveSoftDark(bool softDark) async {
    final prefs = _prefs ?? await SharedPreferences.getInstance();
    await prefs.setBool('dark_palette_soft', softDark);
  }

  ThemeData get lightTheme => AppTheme.light;

  ThemeData get darkTheme => _useSoftDark ? AppTheme.softDark : AppTheme.dark;

  ThemeData get standardDarkTheme => AppTheme.dark;

  ThemeData get softDarkTheme => AppTheme.softDark;
}
