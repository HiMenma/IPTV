import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/models/channel.dart';
import 'package:iptv_player/models/configuration.dart';
import 'package:iptv_player/models/history_entry.dart';
import 'package:iptv_player/providers/theme_provider.dart';
import 'package:iptv_player/theme/app_theme.dart';
import 'package:iptv_player/viewmodels/channel_viewmodel.dart';
import 'package:iptv_player/viewmodels/configuration_viewmodel.dart';
import 'package:iptv_player/views/screens/channel_list_screen.dart';
import 'package:iptv_player/views/screens/configuration_screen.dart';
import 'package:iptv_player/views/screens/home_screen.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

class _LayoutConfigurationViewModel extends ConfigurationViewModel {
  @override
  bool get isLoading => false;

  @override
  String? get error => null;

  @override
  List<Configuration> get configurations => const [];

  @override
  Future<void> loadConfigurations() async {}
}

class _LayoutChannelViewModel extends ChannelViewModel {
  @override
  bool get isLoading => false;

  @override
  String? get error => null;

  @override
  List<Channel> get channels => List<Channel>.generate(
        12,
        (index) => Channel(
          id: 'channel-$index',
          name: 'International News Channel ${index + 1}',
          streamUrl: 'https://example.com/$index.m3u8',
          category: index.isEven ? 'News' : 'Sports',
          configId: 'playlist',
        ),
      );

  @override
  List<Channel> get favorites => const [];

  @override
  List<HistoryEntry> get historyEntries => const [];

  @override
  Future<void> loadChannels(
    String configId, {
    bool forceRefresh = false,
  }) async {}

  @override
  Future<void> loadFavorites() async {}

  @override
  Future<void> loadHistory() async {}
}

void _setViewport(WidgetTester tester, Size size) {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  testWidgets('home fits 320 px and switches to Soft Dark from the menu',
      (tester) async {
    _setViewport(tester, const Size(320, 640));
    final themeProvider = ThemeProvider();
    addTearDown(themeProvider.dispose);

    await tester.pumpWidget(
      MultiProvider(
        providers: [
          ChangeNotifierProvider<ThemeProvider>.value(value: themeProvider),
          ChangeNotifierProvider<ConfigurationViewModel>.value(
            value: _LayoutConfigurationViewModel(),
          ),
        ],
        child: MaterialApp(
          theme: AppTheme.light,
          darkTheme: AppTheme.softDark,
          home: const HomeScreen(),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    expect(find.text('No playlists yet'), findsOneWidget);

    await tester.tap(find.byTooltip('Theme mode'));
    await tester.pumpAndSettle();
    await tester.tap(
      find.widgetWithText(CheckedPopupMenuItem<String>, 'Dark mode'),
    );
    await tester.pumpAndSettle();
    expect(themeProvider.useSoftDark, isFalse);

    await tester.tap(find.byTooltip('Theme mode'));
    await tester.pumpAndSettle();
    await tester.tap(
      find.widgetWithText(CheckedPopupMenuItem<String>, 'Soft dark'),
    );
    await tester.pumpAndSettle();
    expect(themeProvider.themeMode, ThemeMode.dark);
    expect(themeProvider.useSoftDark, isTrue);
  });

  testWidgets('channel list fits narrow and wide layouts in list and grid',
      (tester) async {
    final configuration = Configuration(
      id: 'playlist',
      name: 'Living Room',
      type: ConfigType.m3uNetwork,
      credentials: const {'url': 'https://example.com/list.m3u'},
      createdAt: DateTime(2026),
      updatedAt: DateTime(2026),
    );

    for (final size in const [Size(320, 640), Size(1280, 800)]) {
      _setViewport(tester, size);
      await tester.pumpWidget(
        ChangeNotifierProvider<ChannelViewModel>.value(
          value: _LayoutChannelViewModel(),
          child: MaterialApp(
            theme: AppTheme.light,
            builder: (context, child) => MediaQuery(
              data: MediaQuery.of(
                context,
              ).copyWith(textScaler: const TextScaler.linear(1.2)),
              child: child!,
            ),
            home: ChannelListScreen(
              key: ValueKey(size),
              configuration: configuration,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.text('12 channels'), findsOneWidget);

      await tester.tap(find.byTooltip('Grid View'));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
    }
  });

  testWidgets('configuration form stays usable at 320 px with larger text',
      (tester) async {
    _setViewport(tester, const Size(320, 640));

    await tester.pumpWidget(
      MaterialApp(
        theme: AppTheme.light,
        builder: (context, child) => MediaQuery(
          data: MediaQuery.of(
            context,
          ).copyWith(textScaler: const TextScaler.linear(1.2)),
          child: child!,
        ),
        home: const ConfigurationScreen(),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(ChoiceChip), findsNWidgets(4));
    expect(tester.takeException(), isNull);
  });
}
