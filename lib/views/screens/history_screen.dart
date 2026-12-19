import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:cached_network_image/cached_network_image.dart';
import '../../viewmodels/channel_viewmodel.dart';
import '../../models/channel.dart';
import '../../models/history_entry.dart';
import '../../theme/app_theme.dart';
import '../../utils/time_format.dart';
import 'player_screen.dart';

class HistoryScreen extends StatefulWidget {
  final VoidCallback onBrowsePlaylists;

  const HistoryScreen({super.key, required this.onBrowsePlaylists});

  @override
  State<HistoryScreen> createState() => _HistoryScreenState();
}

class _HistoryScreenState extends State<HistoryScreen>
    with AutomaticKeepAliveClientMixin {
  @override
  bool get wantKeepAlive => true;

  bool _isInitialized = false;

  @override
  void initState() {
    super.initState();
    // Load data on first init
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && !_isInitialized) {
        _isInitialized = true;
        _loadData();
      }
    });
  }

  Future<void> _loadData() async {
    try {
      await context.read<ChannelViewModel>().loadHistory();
      debugPrint('History loaded successfully');
    } catch (e) {
      debugPrint('Error loading history: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    super.build(context); // Required for AutomaticKeepAliveClientMixin
    return Scaffold(
      appBar: AppBar(
        title: const Text('History'),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: () => context.read<ChannelViewModel>().loadHistory(),
            tooltip: 'Refresh',
          ),
          Consumer<ChannelViewModel>(
            builder: (context, viewModel, child) {
              if (viewModel.historyEntries.isNotEmpty) {
                return IconButton(
                  icon: const Icon(Icons.delete_sweep),
                  onPressed: () => _clearHistory(context),
                  tooltip: 'Clear history',
                );
              }
              return const SizedBox.shrink();
            },
          ),
        ],
      ),
      body: Consumer<ChannelViewModel>(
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
                    onPressed: () => viewModel.loadHistory(),
                    child: const Text('Retry'),
                  ),
                ],
              ),
            );
          }

          if (viewModel.historyEntries.isEmpty) {
            return Center(
              child: Padding(
                padding: const EdgeInsets.all(AppSpacing.xl),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.history,
                      size: 56,
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                    const SizedBox(height: AppSpacing.lg),
                    Text(
                      'No history yet',
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: AppSpacing.sm),
                    Text(
                      'Channels you watch will appear here',
                      style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                      ),
                      textAlign: TextAlign.center,
                    ),
                    const SizedBox(height: AppSpacing.xl),
                    FilledButton.icon(
                      onPressed: widget.onBrowsePlaylists,
                      icon: const Icon(Icons.tv),
                      label: const Text('Browse playlists'),
                    ),
                  ],
                ),
              ),
            );
          }

          return ListView.builder(
            padding: const EdgeInsets.all(AppSpacing.sm),
            itemCount: viewModel.historyEntries.length,
            itemExtent: 88.0,
            cacheExtent: 500.0,
            itemBuilder: (context, index) {
              final entry = viewModel.historyEntries[index];
              return _HistoryChannelCard(
                key: ValueKey(entry.channel.id),
                entry: entry,
                onPlay: () => _playChannel(context, entry.channel),
              );
            },
          );
        },
      ),
    );
  }

  void _playChannel(BuildContext context, Channel channel) {
    Navigator.push(
      context,
      MaterialPageRoute(builder: (context) => PlayerScreen(channel: channel)),
    );
  }

  Future<void> _clearHistory(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Clear history'),
        content: const Text(
          'Are you sure you want to clear all browse history?',
        ),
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
            child: const Text('Clear'),
          ),
        ],
      ),
    );

    if (confirmed == true && context.mounted) {
      try {
        await context.read<ChannelViewModel>().clearHistory();
        if (context.mounted) {
          ScaffoldMessenger.of(
            context,
          ).showSnackBar(const SnackBar(content: Text('History cleared')));
        }
      } catch (e) {
        if (context.mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(
              content: const Text('Failed to clear history. Try again.'),
              backgroundColor: Theme.of(context).colorScheme.error,
            ),
          );
        }
      }
    }
  }
}

class _HistoryChannelCard extends StatelessWidget {
  final HistoryEntry entry;
  final VoidCallback onPlay;

  const _HistoryChannelCard({
    super.key,
    required this.entry,
    required this.onPlay,
  });

  @override
  Widget build(BuildContext context) {
    final channel = entry.channel;
    final theme = Theme.of(context);

    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4, horizontal: 4),
      child: ListTile(
        leading: channel.logoUrl != null && channel.logoUrl!.isNotEmpty
            ? CachedNetworkImage(
                imageUrl: channel.logoUrl!,
                width: 50,
                height: 50,
                fit: BoxFit.contain,
                placeholder: (context, url) => const SizedBox(
                  width: 50,
                  height: 50,
                  child: Center(
                    child: SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    ),
                  ),
                ),
                errorWidget: (context, url, error) =>
                    const Icon(Icons.tv, size: 40),
                maxHeightDiskCache: 200,
                maxWidthDiskCache: 200,
                memCacheHeight: 200,
                memCacheWidth: 200,
              )
            : const Icon(Icons.tv, size: 40),
        title: Text(
          channel.name,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: theme.textTheme.titleMedium,
        ),
        subtitle: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            if (channel.category != null)
              Text(
                channel.category!,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.bodySmall,
              ),
            Text(
              formatRelativeTime(entry.watchedAt),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ],
        ),
        trailing: IconButton(
          icon: Icon(Icons.play_arrow, color: theme.colorScheme.primary),
          onPressed: onPlay,
          tooltip: 'Play',
        ),
        onTap: onPlay,
      ),
    );
  }
}
