import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:cached_network_image/cached_network_image.dart';
import '../../viewmodels/channel_viewmodel.dart';
import '../../models/channel.dart';
import '../../models/history_entry.dart';
import '../../theme/app_theme.dart';
import '../../utils/time_format.dart';
import '../widgets/alma_empty_state.dart';
import '../widgets/alma_surface.dart';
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
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(1),
          child:
              Divider(height: 1, thickness: 1, color: context.palette.border),
        ),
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
            return AlmaEmptyState(
              icon: Icons.error_outline_rounded,
              title: viewModel.error!,
              isError: true,
              action: FilledButton(
                onPressed: () => viewModel.loadHistory(),
                child: const Text('Retry'),
              ),
            );
          }

          if (viewModel.historyEntries.isEmpty) {
            return AlmaEmptyState(
              icon: Icons.history_rounded,
              title: 'No history yet',
              message: 'Channels you watch will appear here',
              action: FilledButton.icon(
                onPressed: widget.onBrowsePlaylists,
                icon: const Icon(Icons.tv_rounded, size: 18),
                label: const Text('Browse playlists'),
              ),
            );
          }

          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 960),
              child: ListView.builder(
                padding: const EdgeInsets.all(AppSpacing.md),
                itemCount: viewModel.historyEntries.length,
                cacheExtent: 500,
                itemBuilder: (context, index) {
                  final entry = viewModel.historyEntries[index];
                  return _HistoryChannelCard(
                    key: ValueKey(entry.channel.id),
                    entry: entry,
                    onPlay: () => _playChannel(context, entry.channel),
                  );
                },
              ),
            ),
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

    return AlmaSurface(
      margin: const EdgeInsets.only(bottom: AppSpacing.xs),
      onTap: onPlay,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.sm,
      ),
      child: Row(
        children: [
          _HistoryLogo(url: channel.logoUrl),
          const SizedBox(width: AppSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  channel.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.titleMedium,
                ),
                if (channel.category != null && channel.category!.isNotEmpty)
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
                  style: theme.textTheme.bodySmall,
                ),
              ],
            ),
          ),
          IconButton(
            icon: Icon(
              Icons.play_arrow_rounded,
              color: context.palette.primary,
            ),
            onPressed: onPlay,
            tooltip: 'Play',
          ),
        ],
      ),
    );
  }
}

class _HistoryLogo extends StatelessWidget {
  final String? url;

  const _HistoryLogo({this.url});

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final fallback = Container(
      width: 44,
      height: 44,
      decoration: BoxDecoration(
        color: palette.secondary,
        borderRadius: BorderRadius.circular(AppRadius.row),
        border: Border.all(color: palette.border),
      ),
      child: Icon(Icons.tv_rounded, size: 22, color: palette.mutedForeground),
    );

    if (url == null || url!.isEmpty) return fallback;
    return ClipRRect(
      borderRadius: BorderRadius.circular(AppRadius.row),
      child: CachedNetworkImage(
        imageUrl: url!,
        width: 44,
        height: 44,
        fit: BoxFit.contain,
        placeholder: (context, imageUrl) => fallback,
        errorWidget: (context, imageUrl, error) => fallback,
        maxHeightDiskCache: 200,
        maxWidthDiskCache: 200,
        memCacheHeight: 200,
        memCacheWidth: 200,
      ),
    );
  }
}
