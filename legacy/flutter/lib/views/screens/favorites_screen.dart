import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../../viewmodels/channel_viewmodel.dart';
import '../../models/channel.dart';
import '../../theme/app_theme.dart';
import '../widgets/channel_item.dart';
import '../widgets/alma_empty_state.dart';
import 'player_screen.dart';

class FavoritesScreen extends StatefulWidget {
  final VoidCallback onBrowsePlaylists;

  const FavoritesScreen({super.key, required this.onBrowsePlaylists});

  @override
  State<FavoritesScreen> createState() => _FavoritesScreenState();
}

class _FavoritesScreenState extends State<FavoritesScreen>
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
      await context.read<ChannelViewModel>().loadFavorites();
      debugPrint('Favorites loaded successfully');
    } catch (e) {
      debugPrint('Error loading favorites: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    super.build(context); // Required for AutomaticKeepAliveClientMixin
    return Scaffold(
      appBar: AppBar(
        title: const Text('Favorites'),
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(1),
          child:
              Divider(height: 1, thickness: 1, color: context.palette.border),
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: () => context.read<ChannelViewModel>().loadFavorites(),
            tooltip: 'Refresh',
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
                onPressed: () => viewModel.loadFavorites(),
                child: const Text('Retry'),
              ),
            );
          }

          if (viewModel.favorites.isEmpty) {
            return AlmaEmptyState(
              icon: Icons.favorite_border_rounded,
              title: 'No favorites yet',
              message: 'Mark channels as favorites to see them here',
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
                itemCount: viewModel.favorites.length,
                cacheExtent: 500,
                itemBuilder: (context, index) {
                  final channel = viewModel.favorites[index];
                  return ChannelItem(
                    key: ValueKey(channel.id),
                    channel: channel,
                    onTap: () => _playChannel(context, channel),
                    isFavorite: true,
                    onToggleFavorite: () => _removeFavorite(context, channel),
                    showFavoriteButton: true,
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

  Future<void> _removeFavorite(BuildContext context, Channel channel) async {
    try {
      final viewModel = context.read<ChannelViewModel>();

      // Remove from favorites without reloading everything
      await viewModel.toggleFavorite(channel.id);

      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Removed "${channel.name}" from favorites')),
        );
      }
    } catch (e) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Failed to remove favorite: $e'),
            backgroundColor: Theme.of(context).colorScheme.error,
          ),
        );
      }
    }
  }
}
