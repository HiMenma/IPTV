import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../../models/configuration.dart';
import '../../viewmodels/configuration_viewmodel.dart';
import '../../providers/theme_provider.dart';
import '../../theme/app_theme.dart';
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
    Future.microtask(
      () => context.read<ConfigurationViewModel>().loadConfigurations(),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('My Playlists'),
        actions: [
          Consumer<ThemeProvider>(
            builder: (context, themeProvider, child) {
              return PopupMenuButton<ThemeMode>(
                icon: Icon(_getThemeIcon(themeProvider.themeMode)),
                tooltip: 'Theme mode',
                onSelected: (mode) => themeProvider.setThemeMode(mode),
                itemBuilder: (context) => [
                  CheckedPopupMenuItem(
                    value: ThemeMode.system,
                    checked: themeProvider.themeMode == ThemeMode.system,
                    child: const Text('System default'),
                  ),
                  CheckedPopupMenuItem(
                    value: ThemeMode.light,
                    checked: themeProvider.themeMode == ThemeMode.light,
                    child: const Text('Light mode'),
                  ),
                  CheckedPopupMenuItem(
                    value: ThemeMode.dark,
                    checked: themeProvider.themeMode == ThemeMode.dark,
                    child: const Text('Dark mode'),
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
            return Center(
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Icon(
                    Icons.error_outline,
                    size: 48,
                    color: Theme.of(context).colorScheme.error,
                  ),
                  const SizedBox(height: 16),
                  Text(
                    viewModel.error!,
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
                  const SizedBox(height: 16),
                  FilledButton(
                    onPressed: () => viewModel.loadConfigurations(),
                    child: const Text('Retry'),
                  ),
                ],
              ),
            );
          }

          if (viewModel.configurations.isEmpty) {
            return Center(
              child: Padding(
                padding: const EdgeInsets.all(AppSpacing.xl),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.tv_off,
                      size: 56,
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                    const SizedBox(height: AppSpacing.lg),
                    Text(
                      'No playlists yet',
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: AppSpacing.sm),
                    Text(
                      'Add an M3U link, a local file, or an Xtream account to start watching.',
                      textAlign: TextAlign.center,
                      style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                      ),
                    ),
                    const SizedBox(height: AppSpacing.xl),
                    FilledButton.icon(
                      onPressed: () => _navigateToAddConfiguration(context),
                      icon: const Icon(Icons.add),
                      label: const Text('Add playlist'),
                    ),
                  ],
                ),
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
                child: ReorderableListView.builder(
                  padding: const EdgeInsets.fromLTRB(
                    AppSpacing.md,
                    AppSpacing.sm,
                    AppSpacing.md,
                    AppSpacing.md,
                  ),
                  buildDefaultDragHandles: false,
                  itemCount: viewModel.configurations.length,
                  onReorder: (oldIndex, newIndex) {
                    viewModel.reorderConfigurations(oldIndex, newIndex);
                  },
                  itemBuilder: (context, index) {
                    final config = viewModel.configurations[index];
                    return Padding(
                      key: ValueKey(config.id),
                      padding: const EdgeInsets.symmetric(
                        vertical: AppSpacing.xs,
                      ),
                      child: ConfigurationCard(
                        configuration: config,
                        isReordering: _isReordering,
                        dragHandle: ReorderableDragStartListener(
                          index: index,
                          child: Padding(
                            padding: const EdgeInsets.all(AppSpacing.sm),
                            child: Icon(
                              Icons.drag_indicator,
                              color: Theme.of(
                                context,
                              ).colorScheme.onSurfaceVariant,
                            ),
                          ),
                        ),
                        onTap: () => _navigateToChannelList(context, config),
                        onEdit: () =>
                            _navigateToEditConfiguration(context, config),
                        onDelete: () => _deleteConfiguration(context, config),
                        onClearCache: () =>
                            _clearConfigurationCache(context, config.id),
                      ),
                    );
                  },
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
      context.read<ConfigurationViewModel>().deleteConfiguration(config.id);
    }
  }

  /// 清除该配置的本地缓存（DB + Service 内存缓存），下次进入频道页时重新加载。
  Future<void> _clearConfigurationCache(
    BuildContext context,
    String configId,
  ) async {
    await context.read<ConfigurationViewModel>().refreshConfiguration(configId);
    if (mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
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
