import 'dart:async';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'database/database_helper.dart';
import 'providers/theme_provider.dart';
import 'theme/app_theme.dart';
import 'services/xtream_service.dart';
import 'services/m3u_service.dart';
import 'viewmodels/configuration_viewmodel.dart';
import 'viewmodels/channel_viewmodel.dart';
import 'viewmodels/player_viewmodel.dart';
import 'views/screens/home_screen.dart';
import 'views/screens/favorites_screen.dart';
import 'views/screens/history_screen.dart';
import 'utils/app_logger.dart';

void main() async {
  // 全局兜底：未捕获的异步异常与框架错误全部落到日志文件，避免静默崩溃
  FlutterError.onError = (FlutterErrorDetails details) {
    FlutterError.presentError(details);
    AppLogger.log(
      'FlutterError: ${details.exception}\n${details.stack ?? 'no stack'}',
    );
  };

  runZonedGuarded<Future<void>>(
    () async {
      WidgetsFlutterBinding.ensureInitialized();

      // Initialize logger
      await AppLogger.init();

      // Initialize database factory for Web/Desktop platforms
      DatabaseHelper.initPlatformFactory();

      runApp(const MyApp());
    },
    (Object error, StackTrace stack) {
      AppLogger.log('UncaughtError: $error\n$stack');
    },
  );
}

class MyApp extends StatefulWidget {
  const MyApp({super.key});

  @override
  State<MyApp> createState() => _MyAppState();
}

class _MyAppState extends State<MyApp> {
  // XtreamService / M3UService 实例在多个 ViewModel 间共享，
  // 否则「刷新配置」清掉的只是 ConfigurationViewModel 自己那份副本缓存。
  // 放在 State 中保证 rebuild 时不会重复创建，缓存才能真正被共享与清除。
  final XtreamService _xtreamService = XtreamService();
  final M3UService _m3uService = M3UService();

  @override
  Widget build(BuildContext context) {
    return MultiProvider(
      providers: [
        ChangeNotifierProvider(create: (_) => ThemeProvider()),
        ChangeNotifierProvider(
          create: (_) => ConfigurationViewModel(
            xtreamService: _xtreamService,
            m3uService: _m3uService,
          ),
        ),
        ChangeNotifierProvider(
          create: (_) => ChannelViewModel(
            xtreamService: _xtreamService,
            m3uService: _m3uService,
          ),
        ),
        ChangeNotifierProvider(create: (_) => PlayerViewModel()),
      ],
      child: Consumer<ThemeProvider>(
        builder: (context, themeProvider, child) {
          return MaterialApp(
            debugShowCheckedModeBanner: false,
            title: 'IPTV Player',
            theme: themeProvider.lightTheme,
            darkTheme: themeProvider.darkTheme,
            themeMode: themeProvider.themeMode,
            home: const MainNavigationScreen(),
          );
        },
      ),
    );
  }
}

class MainNavigationScreen extends StatefulWidget {
  const MainNavigationScreen({super.key});

  @override
  State<MainNavigationScreen> createState() => _MainNavigationScreenState();
}

class _MainNavigationScreenState extends State<MainNavigationScreen> {
  int _currentIndex = 0;

  void _selectTab(int index) {
    setState(() {
      _currentIndex = index;
    });
  }

  @override
  Widget build(BuildContext context) {
    final screens = <Widget>[
      const HomeScreen(),
      FavoritesScreen(onBrowsePlaylists: () => _selectTab(0)),
      HistoryScreen(onBrowsePlaylists: () => _selectTab(0)),
    ];

    final useRail = MediaQuery.sizeOf(context).width >= 720;
    if (useRail) {
      return Scaffold(
        body: Row(
          children: [
            SafeArea(
              child: _AlmaSidebar(
                selectedIndex: _currentIndex,
                onSelected: _selectTab,
              ),
            ),
            const VerticalDivider(width: 1),
            Expanded(
              child: IndexedStack(index: _currentIndex, children: screens),
            ),
          ],
        ),
      );
    }

    return Scaffold(
      body: IndexedStack(index: _currentIndex, children: screens),
      bottomNavigationBar: DecoratedBox(
        decoration: BoxDecoration(
          border: Border(
            top: BorderSide(color: context.palette.sidebarBorder),
          ),
        ),
        child: NavigationBar(
          selectedIndex: _currentIndex,
          onDestinationSelected: _selectTab,
          destinations: const [
            NavigationDestination(icon: Icon(Icons.tv), label: 'Playlists'),
            NavigationDestination(
              icon: Icon(Icons.favorite),
              label: 'Favorites',
            ),
            NavigationDestination(icon: Icon(Icons.history), label: 'History'),
          ],
          labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
        ),
      ),
    );
  }
}

class _AlmaSidebar extends StatelessWidget {
  final int selectedIndex;
  final ValueChanged<int> onSelected;

  const _AlmaSidebar({required this.selectedIndex, required this.onSelected});

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Container(
      width: 196,
      color: palette.sidebar,
      padding: const EdgeInsets.all(AppSpacing.sm),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.sm,
              AppSpacing.xs,
              AppSpacing.sm,
              AppSpacing.md,
            ),
            child: Row(
              children: [
                Container(
                  width: 28,
                  height: 28,
                  decoration: BoxDecoration(
                    color: palette.primary,
                    borderRadius: BorderRadius.circular(AppRadius.row),
                  ),
                  child: Icon(
                    Icons.tv_rounded,
                    size: 18,
                    color: palette.primaryForeground,
                  ),
                ),
                const SizedBox(width: AppSpacing.sm),
                Text(
                  'IPTV',
                  style: Theme.of(context).textTheme.titleLarge?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                ),
              ],
            ),
          ),
          Text(
            'LIBRARY',
            style: Theme.of(context).textTheme.labelSmall,
          ),
          const SizedBox(height: AppSpacing.xs),
          _SidebarItem(
            icon: Icons.tv_rounded,
            label: 'Playlists',
            selected: selectedIndex == 0,
            onTap: () => onSelected(0),
          ),
          _SidebarItem(
            icon: Icons.favorite_border_rounded,
            label: 'Favorites',
            selected: selectedIndex == 1,
            onTap: () => onSelected(1),
          ),
          _SidebarItem(
            icon: Icons.history_rounded,
            label: 'History',
            selected: selectedIndex == 2,
            onTap: () => onSelected(2),
          ),
        ],
      ),
    );
  }
}

class _SidebarItem extends StatelessWidget {
  final IconData icon;
  final String label;
  final bool selected;
  final VoidCallback onTap;

  const _SidebarItem({
    required this.icon,
    required this.label,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.xs),
      child: Semantics(
        selected: selected,
        button: true,
        label: label,
        child: Material(
          color: selected ? palette.sidebarAccent : Colors.transparent,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.row),
            side: BorderSide(
              color: selected
                  ? (palette.isLight
                      ? palette.cardEdge.withValues(alpha: 0.7)
                      : palette.foreground.withValues(alpha: 0.08))
                  : Colors.transparent,
            ),
          ),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: onTap,
            hoverColor: palette.muted,
            splashFactory: NoSplash.splashFactory,
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                minHeight: AppMetrics.hitTarget,
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: AppSpacing.xs,
                ),
                child: Row(
                  children: [
                    Icon(
                      icon,
                      size: 17,
                      color:
                          selected ? palette.foreground : palette.rowForeground,
                    ),
                    const SizedBox(width: AppSpacing.sm),
                    Expanded(
                      child: Text(
                        label,
                        style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                              fontWeight:
                                  selected ? FontWeight.w500 : FontWeight.w400,
                              color: selected
                                  ? palette.foreground
                                  : palette.rowForeground,
                            ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
