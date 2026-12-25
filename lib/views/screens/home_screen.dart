import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../../models/configuration.dart';
import '../../viewmodels/configuration_viewmodel.dart';
import '../../providers/theme_provider.dart';
import '../../theme/app_theme.dart';
import '../widgets/alma_empty_state.dart';
import '../widgets/configuration_card.dart';
import 'configuration_screen.dart';
import 'channel_list_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  bool _isReordering = false;

  @override
  void initState() {
    super.initState();
    Future.microtask(() {
      if (!mounted) return;
      context.read<ConfigurationViewModel>().loadConfigurations();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('My Playlists'),
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(1),
          child: Divider(
            height: 1,
            thickness: 1,
            color: context.palette.border,
          ),
        ),
        actions: [
          Consumer<ThemeProvider>(
            builder: (context, themeProvider, child) {
              return PopupMenuButton<String>(
                icon: Icon(_getThemeIcon(themeProvider.themeMode)),
                tooltip: 'Theme mode',
                onSelected: (value) {
                  switch (value) {
                    case 'system':
                      themeProvider.setThemeMode(ThemeMode.system);
                    case 'light':
                      themeProvider.setThemeMode(ThemeMode.light);
                    case 'dark':
                      themeProvider.setThemeMode(ThemeMode.dark);
                      themeProvider.setDarkVariant(softDark: false);
                    case 'soft_dark':
                      themeProvider.setThemeMode(ThemeMode.dark);
                      themeProvider.setDarkVariant(softDark: true);
                  }
                },
                itemBuilder: (context) => [
                  CheckedPopupMenuItem(
                    value: 'system',
                    checked: themeProvider.themeMode == ThemeMode.system,
                    child: const Text('System default'),
                  ),
                  CheckedPopupMenuItem(
                    value: 'light',
                    checked: themeProvider.themeMode == ThemeMode.light,
                    child: const Text('Light mode'),
                  ),
                  CheckedPopupMenuItem(
                    value: 'dark',
                    checked: themeProvider.themeMode == ThemeMode.dark &&
                        !themeProvider.useSoftDark,
                    child: const Text('Dark mode'),
                  ),
                  CheckedPopupMenuItem(
                    value: 'soft_dark',
                    checked: themeProvider.themeMode == ThemeMode.dark &&
                        themeProvider.useSoftDark,
                    child: const Text('Soft dark'),
                  ),
                ],
              );
            },
          ),
          IconButton(
            icon: Icon(_isReordering ? Icons.check : Icons.reorder),
            tooltip: _isReordering ? 'Done reordering' : 'Reorder playlists',
            onPressed: () => setState(() => _isReordering = !_isReordering),
          ),
          IconButton(
            icon: const Icon(Icons.add),
            tooltip: 'Add playlist',
            onPressed: () => _navigateToAddConfiguration(context),
          ),
        ],
      ),
      body: Consumer<ConfigurationViewModel>(
        builder: (context, viewModel, child) {
          if (viewModel.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          if (viewModel.error != null) {
            return AlmaEmptyState(
              icon: Icons.error_outline_rounded,
              title: viewModel.error!,
              isError: true,
              action: FilledButton(
                onPressed: () => viewModel.loadConfigurations(),
                child: const Text('Retry'),
              ),
            );
          }

          if (viewModel.configurations.isEmpty) {
            return AlmaEmptyState(
              icon: Icons.tv_off_outlined,
              title: 'No playlists yet',
              message:
                  'Add an M3U link, a local file, or an Xtream account to start watching.',
              action: FilledButton.icon(
                onPressed: () => _navigateToAddConfiguration(context),
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Add playlist'),
              ),
            );
          }

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.lg,
                  AppSpacing.md,
                  AppSpacing.lg,
                  AppSpacing.xs,
                ),
                child: Text(
                  'Choose a source to start browsing channels.',
                  style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                      ),
                ),
              ),
              Expanded(
                child: Align(
                  alignment: Alignment.topCenter,
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 860),
                    child: ReorderableListView.builder(
                      padding: const EdgeInsets.all(AppSpacing.lg),
                      buildDefaultDragHandles: false,
                      itemCount: viewModel.configurations.length,
                      onReorder: (oldIndex, newIndex) {
                        viewModel.reorderConfigurations(oldIndex, newIndex);
                      },
                      itemBuilder: (context, index) {
                        final config = viewModel.configurations[index];
                        return Padding(
                          key: ValueKey(config.id),
                          padding: const EdgeInsets.only(
                            bottom: AppSpacing.sm,
                          ),
                          child: ConfigurationCard(
                            configuration: config,
                            isReordering: _isReordering,
                            dragHandle: ReorderableDragStartListener(
                              index: index,
                              child: Padding(
                                padding: const EdgeInsets.all(AppSpacing.sm),
                                child: Icon(
                                  Icons.drag_indicator_rounded,
                                  color: context.palette.mutedForeground,
                                ),
                              ),
                            ),
                            onTap: () =>
                                _navigateToChannelList(context, config),
                            onEdit: () =>
                                _navigateToEditConfiguration(context, config),
                            onDelete: () =>
                                _deleteConfiguration(context, config),
                            onClearCache: () =>
                                _clearConfigurationCache(context, config.id),
                          ),
                        );
                      },
                    ),
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }

  void _navigateToChannelList(BuildContext context, Configuration config) {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (context) => ChannelListScreen(configuration: config),
      ),
    );
  }

  void _navigateToAddConfiguration(BuildContext context) {
    Navigator.push(
      context,
      MaterialPageRoute(builder: (context) => const ConfigurationScreen()),
    );
  }

  void _navigateToEditConfiguration(
    BuildContext context,
    Configuration config,
  ) {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (context) => ConfigurationScreen(configuration: config),
      ),
    );
  }

  Future<void> _deleteConfiguration(
    BuildContext context,
    Configuration config,
  ) async {
    final viewModel = context.read<ConfigurationViewModel>();
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete playlist'),
        content: Text('Are you sure you want to delete "${config.name}"?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            style: TextButton.styleFrom(
              foregroundColor: Theme.of(context).colorScheme.error,
            ),
            child: const Text('Delete'),
          ),
        ],
      ),
    );

    if (confirmed == true && mounted) {
      viewModel.deleteConfiguration(config.id);
    }
  }

  /// 清除该配置的本地缓存（DB + Service 内存缓存），下次进入频道页时重新加载。
  Future<void> _clearConfigurationCache(
    BuildContext context,
    String configId,
  ) async {
    final viewModel = context.read<ConfigurationViewModel>();
    final messenger = ScaffoldMessenger.of(context);
    await viewModel.refreshConfiguration(configId);
    if (mounted) {
      messenger.showSnackBar(
        const SnackBar(
          content: Text('Cache cleared. Reopen this playlist to reload.'),
        ),
      );
    }
  }

  IconData _getThemeIcon(ThemeMode mode) {
    switch (mode) {
      case ThemeMode.system:
        return Icons.brightness_auto;
      case ThemeMode.light:
        return Icons.light_mode;
      case ThemeMode.dark:
        return Icons.dark_mode;
    }
  }
}
