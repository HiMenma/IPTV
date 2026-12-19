import 'package:flutter/foundation.dart';
import '../models/channel.dart';
import '../models/history_entry.dart';
import '../repositories/favorite_repository_sqlite.dart';
import '../repositories/history_repository_sqlite.dart';
import '../repositories/configuration_repository.dart';
import '../repositories/channel_cache_repository_sqlite.dart';
import '../services/xtream_service.dart';
import '../services/m3u_service.dart';
import '../utils/log_redactor.dart';
import '../models/configuration.dart';

class ChannelViewModel extends ChangeNotifier {
  final FavoriteRepositorySQLite _favoriteRepository;
  final HistoryRepositorySQLite _historyRepository;
  final ConfigurationRepository _configRepository;
  final ChannelCacheRepositorySQLite _cacheRepository;
  final XtreamService _xtreamService;
  final M3UService _m3uService;

  List<Channel> _channels = [];
  List<Channel> _favorites = [];
  List<HistoryEntry> _historyEntries = [];
  Set<String> _favoriteIds = {};
  bool _isLoading = false;
  String? _error;

  ChannelViewModel({
    FavoriteRepositorySQLite? favoriteRepository,
    HistoryRepositorySQLite? historyRepository,
    ConfigurationRepository? configRepository,
    ChannelCacheRepositorySQLite? cacheRepository,
    XtreamService? xtreamService,
    M3UService? m3uService,
  }) : _favoriteRepository = favoriteRepository ?? FavoriteRepositorySQLite(),
       _historyRepository = historyRepository ?? HistoryRepositorySQLite(),
       _configRepository = configRepository ?? ConfigurationRepository(),
       _cacheRepository = cacheRepository ?? ChannelCacheRepositorySQLite(),
       _xtreamService = xtreamService ?? XtreamService(),
       _m3uService = m3uService ?? M3UService();

  List<Channel> get channels => _channels;
  List<Channel> get favorites => _favorites;
  List<HistoryEntry> get historyEntries => _historyEntries;
  bool get isLoading => _isLoading;
  String? get error => _error;

  Future<void> loadChannels(
    String configId, {
    bool forceRefresh = false,
  }) async {
    _isLoading = true;
    _error = null;
    notifyListeners();

    try {
      final config = await _configRepository.getById(configId);
      if (config == null) {
        throw Exception('Configuration not found');
      }

      // Try to load from cache first (unless force refresh)
      if (!forceRefresh) {
        final cachedChannels = await _cacheRepository.loadChannels(configId);
        if (cachedChannels != null && cachedChannels.isNotEmpty) {
          _channels = cachedChannels;
          debugPrint(
            'Loaded ${_channels.length} channels from cache for $configId',
          );

          // Load favorite IDs for quick lookup
          await _loadFavoriteIds();

          _isLoading = false;
          notifyListeners();
          return;
        }
      }

      // Load from source
      debugPrint(
        'Loading channels from source for $configId (forceRefresh: $forceRefresh)',
      );

      switch (config.type) {
        case ConfigType.xtream:
          final serverUrl = config.credentials['serverUrl'] as String;
          final username = config.credentials['username'] as String;
          final password = config.credentials['password'] as String;
          _channels = await _xtreamService.getChannels(
            serverUrl,
            username,
            password,
            config.id,
            forceRefresh: forceRefresh,
          );
          break;

        case ConfigType.m3uNetwork:
          final url = config.credentials['url'] as String;
          _channels = await _m3uService.parseNetworkFile(
            url,
            config.id,
            forceRefresh: forceRefresh,
          );
          break;

        case ConfigType.m3uLocal:
          final filePath = config.credentials['filePath'] as String;
          _channels = await _m3uService.parseLocalFile(
            filePath,
            config.id,
            forceRefresh: forceRefresh,
          );
          break;

        case ConfigType.directLink:
          final url = config.credentials['url'] as String;
          _channels = [
            Channel(
              id: config.id, // Use config ID as channel ID for unique reference
              name: config.name,
              streamUrl: url,
              configId: config.id,
              category: 'Direct Link',
            ),
          ];
          break;
      }

      // Save to cache
      await _cacheRepository.saveChannels(configId, _channels);
      debugPrint('Saved ${_channels.length} channels to cache for $configId');

      // Load favorite IDs for quick lookup
      await _loadFavoriteIds();
    } catch (e) {
      // 加载失败时保留用户已看到的旧列表，避免一次网络抖动就清空界面
      _error = 'Failed to load channels: ${redactUrl(e.toString())}';
      debugPrint('Error loading channels: ${redactUrl(e.toString())}');
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> _loadFavoriteIds() async {
    try {
      final favoriteRecords = await _favoriteRepository.getAll();
      _favoriteIds = favoriteRecords.map((f) => f.channelId).toSet();
    } catch (e) {
      _favoriteIds = {};
    }
  }

  Future<void> loadFavorites() async {
    _isLoading = true;
    _error = null;
    notifyListeners();

    try {
      final favoriteRecords = await _favoriteRepository.getAll();
      _favoriteIds = favoriteRecords.map((f) => f.channelId).toSet();

      if (_favoriteIds.isEmpty) {
        _favorites = [];
        return;
      }

      // Batch load channels from cache by IDs
      _favorites = await _cacheRepository.getChannelsByIds(
        _favoriteIds.toList(),
      );

      debugPrint(
        'Loaded ${_favorites.length} favorite channels from database cache',
      );
    } catch (e) {
      _error = 'Failed to load favorites: $e';
      _favorites = [];
      debugPrint('Error loading favorites: $e');
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> loadHistory() async {
    _isLoading = true;
    _error = null;
    notifyListeners();

    try {
      final historyRecords = await _historyRepository.getAll();
      if (historyRecords.isEmpty) {
        _historyEntries = [];
        return;
      }

      final historyIds = historyRecords.map((r) => r.channelId).toList();

      // Batch load channels from cache
      final unsortedChannels = await _cacheRepository.getChannelsByIds(
        historyIds,
      );

      // Re-sort to maintain history order (newest first)
      final channelMap = {
        for (var channel in unsortedChannels) channel.id: channel,
      };
      _historyEntries = [
        for (final record in historyRecords)
          if (channelMap[record.channelId] != null)
            HistoryEntry(
              channel: channelMap[record.channelId]!,
              watchedAt: record.watchedAt,
            ),
      ];

      debugPrint(
        'Loaded ${_historyEntries.length} history channels from database cache',
      );
    } catch (e) {
      _error = 'Failed to load history: $e';
      _historyEntries = [];
      debugPrint('Error loading history: $e');
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  bool isFavorite(String channelId) {
    return _favoriteIds.contains(channelId);
  }

  Future<void> toggleFavorite(String channelId) async {
    try {
      final wasFavorite = _favoriteIds.contains(channelId);

      if (wasFavorite) {
        await _favoriteRepository.remove(channelId);
        _favoriteIds.remove(channelId);

        // Remove from favorites list without reloading
        _favorites.removeWhere((channel) => channel.id == channelId);
      } else {
        await _favoriteRepository.add(channelId);
        _favoriteIds.add(channelId);

        // Note: When adding a favorite, we don't add to _favorites list here
        // because we don't have the Channel object. It will be loaded next time
        // the favorites screen is opened.
      }

      // Notify listeners to update UI
      notifyListeners();
    } catch (e) {
      _error = 'Failed to toggle favorite: $e';
      notifyListeners();
      rethrow;
    }
  }

  Future<void> clearHistory() async {
    try {
      await _historyRepository.clear();
      _historyEntries = [];
      notifyListeners();
    } catch (e) {
      _error = 'Failed to clear history: $e';
      notifyListeners();
      rethrow;
    }
  }
}
