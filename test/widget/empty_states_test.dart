import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:iptv_player/models/channel.dart';
import 'package:iptv_player/models/configuration.dart';
import 'package:iptv_player/models/history_entry.dart';
import 'package:iptv_player/providers/theme_provider.dart';
import 'package:iptv_player/theme/app_theme.dart';
import 'package:iptv_player/viewmodels/channel_viewmodel.dart';
import 'package:iptv_player/viewmodels/configuration_viewmodel.dart';
import 'package:iptv_player/views/screens/configuration_screen.dart';
import 'package:iptv_player/views/screens/favorites_screen.dart';
import 'package:iptv_player/views/screens/history_screen.dart';
import 'package:iptv_player/views/screens/home_screen.dart';

class _EmptyConfigurationViewModel extends ConfigurationViewModel {
  @override
  bool get isLoading => false;

  @override
  String? get error => null;

  @override
  List<Configuration> get configurations => const [];

  @override
  Future<void> loadConfigurations() async {}
}

class _EmptyChannelViewModel extends ChannelViewModel {
  @override
  bool get isLoading => false;

  @override
  String? get error => null;

  @override
  List<Channel> get favorites => const [];

  @override
  List<HistoryEntry> get historyEntries => const [];

  @override
  Future<void> loadFavorites() async {}

  @override
  Future<void> loadHistory() async {}
}

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  testWidgets('home empty state offers Add playlist and opens the form',
      (tester) async {
    await tester.pumpWidget(
      MultiProvider(
        providers: [
          ChangeNotifierProvider<ThemeProvider>(create: (_) => ThemeProvider()),
          ChangeNotifierProvider<ConfigurationViewModel>.value(
            value: _EmptyConfigurationViewModel(),
          ),
        ],
        child: MaterialApp(theme: AppTheme.light, home: const HomeScreen()),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('No playlists yet'), findsOneWidget);
    expect(find.text('Add playlist'), findsOneWidget);

    await tester.tap(find.text('Add playlist'));
    await tester.pumpAndSettle();

    expect(find.byType(ConfigurationScreen), findsOneWidget);
  });

  testWidgets('favorites empty state calls onBrowsePlaylists', (tester) async {
    var taps = 0;
    await tester.pumpWidget(
      ChangeNotifierProvider<ChannelViewModel>.value(
        value: _EmptyChannelViewModel(),
        child: MaterialApp(
          theme: AppTheme.light,
          home: FavoritesScreen(onBrowsePlaylists: () => taps++),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('No favorites yet'), findsOneWidget);
    await tester.tap(find.text('Browse playlists'));
    expect(taps, 1);
  });

  testWidgets('history empty state calls onBrowsePlaylists', (tester) async {
    var taps = 0;
    await tester.pumpWidget(
      ChangeNotifierProvider<ChannelViewModel>.value(
        value: _EmptyChannelViewModel(),
        child: MaterialApp(
          theme: AppTheme.light,
          home: HistoryScreen(onBrowsePlaylists: () => taps++),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('No history yet'), findsOneWidget);
    await tester.tap(find.text('Browse playlists'));
    expect(taps, 1);
  });
}
