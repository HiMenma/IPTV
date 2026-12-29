import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:provider/provider.dart';
import 'dart:io';
import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:path_provider/path_provider.dart';
import '../../models/configuration.dart';
import '../../models/channel.dart';
import '../../viewmodels/channel_viewmodel.dart';
import '../../services/m3u_service.dart';
import '../../theme/app_theme.dart';
import '../../utils/app_logger.dart';
import '../widgets/channel_list_item.dart';
import '../widgets/channel_grid_item.dart';
import '../widgets/alma_empty_state.dart';
import 'player_screen.dart';

class ChannelListScreen extends StatefulWidget {
  final Configuration configuration;

  const ChannelListScreen({super.key, required this.configuration});

  @override
  State<ChannelListScreen> createState() => _ChannelListScreenState();
}

class _ChannelListScreenState extends State<ChannelListScreen> {
  final TextEditingController _searchController = TextEditingController();
  String _searchQuery = '';
  String? _selectedCategory;

  // Selection mode state
  bool _isSelectionMode = false;
  final Set<String> _selectedChannelIds = {};

  // View mode state
  bool _isGridView = false;
  bool _favoritesOnly = false;

  @override
  void initState() {
    super.initState();
    Future.microtask(() {
      if (!mounted) return;
      context.read<ChannelViewModel>().loadChannels(widget.configuration.id);
    });
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Consumer<ChannelViewModel>(
      builder: (context, viewModel, child) {
        final filteredChannels = _getFilteredChannels(
          viewModel.channels,
          viewModel,
        );
        final categories = _getCategories(viewModel.channels);

        return Scaffold(
          appBar: AppBar(
            title: _isSelectionMode
                ? Text('${_selectedChannelIds.length} Selected')
                : Text(widget.configuration.name),
            leading: _isSelectionMode
                ? IconButton(
                    icon: const Icon(Icons.close),
                    onPressed: () => setState(() {
                      _isSelectionMode = false;
                      _selectedChannelIds.clear();
                    }),
                  )
                : null,
            actions: [
              if (_isSelectionMode) ...[
                IconButton(
                  icon: const Icon(Icons.select_all),
                  tooltip: 'Select all',
                  onPressed: () => setState(() {
                    if (_selectedChannelIds.length == filteredChannels.length) {
                      _selectedChannelIds.clear();
                    } else {
                      _selectedChannelIds.addAll(
                        filteredChannels.map((c) => c.id),
                      );
                    }
                  }),
                ),
                IconButton(
                  icon: const Icon(Icons.download),
                  tooltip: 'Export to M3U',
                  onPressed: _selectedChannelIds.isEmpty
                      ? null
                      : () => _exportSelected(filteredChannels),
                ),
              ] else ...[
                IconButton(
                  icon: Icon(_isGridView ? Icons.view_list : Icons.grid_view),
                  tooltip: _isGridView ? 'List View' : 'Grid View',
                  onPressed: () => setState(() => _isGridView = !_isGridView),
                ),
                IconButton(
                  icon: const Icon(Icons.refresh),
                  tooltip: 'Reload channels',
                  onPressed: () => viewModel.loadChannels(
                    widget.configuration.id,
                    forceRefresh: true,
                  ),
                ),
              ],
            ],
          ),
          body: Column(
            children: [
              if (!_isSelectionMode)
                _buildSearchAndFilter(
                  categories,
                  filteredChannels.length,
                  viewModel.channels.length,
                ),
              Divider(height: 1, thickness: 1, color: context.palette.border),
              // 列表非空但仍有错误时，用一条紧凑提示保留错误信号，避免错误被静默吞掉
              if (viewModel.error != null && viewModel.channels.isNotEmpty)
                _buildInlineError(viewModel.error!),
              Expanded(
                child: _buildChannelContainer(viewModel, filteredChannels),
              ),
            ],
          ),
        );
      },
    );
  }

  /// 顶部的非阻断式错误提示条（仅使用既有 Material 组件，无新增依赖）。
  Widget _buildInlineError(String message) {
    final colorScheme = Theme.of(context).colorScheme;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: context.palette.muted,
        border: Border(bottom: BorderSide(color: context.palette.border)),
      ),
      child: Text(
        message,
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
        style: Theme.of(
          context,
        ).textTheme.bodySmall?.copyWith(color: colorScheme.error),
      ),
    );
  }

  Widget _buildSearchAndFilter(
    List<String> categories,
    int shownCount,
    int totalCount,
  ) {
    final palette = context.palette;
    return Container(
      color: palette.background,
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.lg,
        AppSpacing.md,
        AppSpacing.lg,
        AppSpacing.sm,
      ),
      child: Align(
        alignment: Alignment.centerLeft,
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 1200),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                controller: _searchController,
                style: Theme.of(context).textTheme.bodyMedium,
                decoration: InputDecoration(
                  isDense: true,
                  hintText: 'Search channels...',
                  prefixIcon: const Icon(Icons.search_rounded, size: 20),
                  suffixIcon: _searchQuery.isNotEmpty
                      ? IconButton(
                          icon: const Icon(Icons.close_rounded, size: 18),
                          onPressed: () {
                            _searchController.clear();
                            setState(() => _searchQuery = '');
                          },
                        )
                      : null,
                ),
                textInputAction: TextInputAction.search,
                onChanged: (value) => setState(() => _searchQuery = value),
              ),
              const SizedBox(height: AppSpacing.sm),
              Row(
                children: [
                  Expanded(
                    child: Text(
                      shownCount == totalCount
                          ? '$totalCount channels'
                          : '$shownCount of $totalCount channels',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                            color: palette.mutedForeground,
                          ),
                    ),
                  ),
                  ChoiceChip(
                    label: const Text('Favorites'),
                    selected: _favoritesOnly,
                    showCheckmark: false,
                    onSelected: (selected) =>
                        setState(() => _favoritesOnly = selected),
                  ),
                ],
              ),
              if (categories.isNotEmpty) ...[
                const SizedBox(height: AppSpacing.xs),
                SizedBox(
                  height: AppMetrics.hitTarget,
                  child: ListView.builder(
                    scrollDirection: Axis.horizontal,
                    itemCount: categories.length + 1,
                    itemBuilder: (context, index) {
                      final category =
                          index == 0 ? null : categories[index - 1];
                      final isSelected = _selectedCategory == category;
                      return Padding(
                        padding: const EdgeInsets.only(
                          right: AppSpacing.xs,
                        ),
                        child: ChoiceChip(
                          label: Text(category ?? 'All'),
                          selected: isSelected,
                          showCheckmark: false,
                          onSelected: (selected) {
                            setState(
                              () => _selectedCategory =
                                  selected ? category : null,
                            );
                          },
                        ),
                      );
                    },
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildChannelContainer(
    ChannelViewModel viewModel,
    List<Channel> channels,
  ) {
    if (viewModel.isLoading) {
      return const Center(child: CircularProgressIndicator());
    }
    // 仅在没有任何可展示内容时才全屏报错；已有列表时继续渲染，交由顶部提示呈现错误
    if (viewModel.error != null && viewModel.channels.isEmpty) {
      return AlmaEmptyState(
        icon: Icons.error_outline_rounded,
        title: viewModel.error!,
        isError: true,
        action: FilledButton(
          onPressed: () => viewModel.loadChannels(
            widget.configuration.id,
            forceRefresh: true,
          ),
          child: const Text('Retry'),
        ),
      );
    }
    if (channels.isEmpty) {
      return _buildEmptyState();
    }

    return Align(
      alignment: Alignment.topCenter,
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 1200),
        child: _isGridView
            ? GridView.builder(
                padding: const EdgeInsets.all(AppSpacing.lg),
                gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
                  maxCrossAxisExtent: 160,
                  childAspectRatio: 0.72,
                  crossAxisSpacing: AppSpacing.md,
                  mainAxisSpacing: AppSpacing.md,
                ),
                itemCount: channels.length,
                itemBuilder: (context, index) {
                  final channel = channels[index];
                  final isSelected = _selectedChannelIds.contains(channel.id);
                  return ChannelGridItem(
                    channel: channel,
                    isFavorite: viewModel.isFavorite(channel.id),
                    isSelected: _isSelectionMode ? isSelected : false,
                    onTap: () {
                      if (_isSelectionMode) {
                        _toggleSelection(channel.id);
                      } else {
                        _navigateToPlayer(context, channel);
                      }
                    },
                    onLongPress: () {
                      if (!_isSelectionMode) {
                        setState(() {
                          _isSelectionMode = true;
                          _selectedChannelIds.add(channel.id);
                        });
                      }
                    },
                    onFavoriteToggle: () =>
                        viewModel.toggleFavorite(channel.id),
                  );
                },
              )
            : ListView.builder(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
                itemCount: channels.length,
                itemBuilder: (context, index) {
                  final channel = channels[index];
                  final isSelected = _selectedChannelIds.contains(channel.id);
                  return ChannelListItem(
                    channel: channel,
                    isFavorite: viewModel.isFavorite(channel.id),
                    isSelected: _isSelectionMode ? isSelected : false,
                    onTap: () {
                      if (_isSelectionMode) {
                        _toggleSelection(channel.id);
                      } else {
                        _navigateToPlayer(context, channel);
                      }
                    },
                    onLongPress: () {
                      if (!_isSelectionMode) {
                        setState(() {
                          _isSelectionMode = true;
                          _selectedChannelIds.add(channel.id);
                        });
                      }
                    },
                    onFavoriteToggle: () =>
                        viewModel.toggleFavorite(channel.id),
                  );
                },
              ),
      ),
    );
  }

  void _toggleSelection(String id) {
    setState(() {
      if (_selectedChannelIds.contains(id)) {
        _selectedChannelIds.remove(id);
        if (_selectedChannelIds.isEmpty) {
          _isSelectionMode = false;
        }
      } else {
        _selectedChannelIds.add(id);
      }
    });
  }

  Widget _buildEmptyState() {
    final hasFilter =
        _searchQuery.isNotEmpty || _selectedCategory != null || _favoritesOnly;
    final query = _searchQuery.trim();

    if (!hasFilter) {
      return const AlmaEmptyState(
        icon: Icons.live_tv_outlined,
        title: 'No channels in this playlist',
      );
    }

    return AlmaEmptyState(
      icon: Icons.search_off_rounded,
      title: query.isNotEmpty
          ? 'No channels match "$query"'
          : 'No channels match these filters',
      action: OutlinedButton(
        onPressed: () {
          _searchController.clear();
          setState(() {
            _searchQuery = '';
            _selectedCategory = null;
            _favoritesOnly = false;
          });
        },
        child: const Text('Clear search'),
      ),
    );
  }

  List<Channel> _getFilteredChannels(
    List<Channel> allChannels,
    ChannelViewModel viewModel,
  ) {
    return allChannels.where((channel) {
      final matchesSearch = channel.name.toLowerCase().contains(
            _searchQuery.toLowerCase(),
          );
      final matchesCategory =
          _selectedCategory == null || channel.category == _selectedCategory;
      final matchesFavorites =
          !_favoritesOnly || viewModel.isFavorite(channel.id);
      return matchesSearch && matchesCategory && matchesFavorites;
    }).toList();
  }

  List<String> _getCategories(List<Channel> allChannels) {
    final categories = allChannels
        .map((c) => c.category)
        .where((cat) => cat != null && cat.isNotEmpty)
        .cast<String>()
        .toSet()
        .toList();
    categories.sort();
    return categories;
  }

  void _navigateToPlayer(BuildContext context, Channel channel) {
    Navigator.push(
      context,
      MaterialPageRoute(builder: (context) => PlayerScreen(channel: channel)),
    );
  }

  Future<void> _exportSelected(List<Channel> allFiltered) async {
    final selectedChannels =
        allFiltered.where((c) => _selectedChannelIds.contains(c.id)).toList();
    if (selectedChannels.isEmpty) return;

    final m3uContent = M3UService().exportToM3U(selectedChannels);
    final messenger = ScaffoldMessenger.of(context);

    try {
      if (kIsWeb) {
        await Clipboard.setData(ClipboardData(text: m3uContent));
        if (mounted) {
          messenger.showSnackBar(
            const SnackBar(
              content: Text('M3U content copied to clipboard (Web)'),
            ),
          );
        }
      } else {
        final directory = await getTemporaryDirectory();
        final file = File('${directory.path}/exported_channels.m3u');
        await file.writeAsString(m3uContent);

        await Clipboard.setData(ClipboardData(text: m3uContent));
        if (mounted) {
          messenger.showSnackBar(
            SnackBar(
              content: Text(
                'Exported ${selectedChannels.length} channels. Content copied to clipboard.',
              ),
            ),
          );
        }
      }
      setState(() {
        _isSelectionMode = false;
        _selectedChannelIds.clear();
      });
    } catch (e) {
      AppLogger.log('ChannelList: export failed: $e');
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text("Couldn't export the selected channels. Try again."),
          ),
        );
      }
    }
  }
}
