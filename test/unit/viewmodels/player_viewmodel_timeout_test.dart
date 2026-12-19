import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/models/channel.dart';
import 'package:iptv_player/services/player_service.dart';
import 'package:iptv_player/viewmodels/player_viewmodel.dart';

class _PendingPlayerService extends PlayerService {
  int stopCalls = 0;
  final Completer<void> _pending = Completer<void>();

  @override
  Future<void> play(String streamUrl, {bool isRetry = false}) =>
      _pending.future;

  @override
  Future<void> stop() async {
    stopCalls++;
  }
}

void main() {
  test('connect timeout leaves the loading state with a clear error', () async {
    final service = _PendingPlayerService();
    final viewModel = PlayerViewModel(
      playerService: service,
      connectTimeout: const Duration(milliseconds: 30),
    );
    final channel = Channel(
      id: 'cnn',
      name: 'CNN',
      streamUrl: 'https://example.com/cnn.m3u8',
      configId: 'config',
    );

    unawaited(viewModel.playChannel(channel));
    await Future<void>.delayed(const Duration(milliseconds: 120));

    expect(viewModel.state, PlayerState.error);
    expect(viewModel.error,
        'Connection timed out. Check the source and try again.');
    expect(service.stopCalls, 1);

    viewModel.dispose();
  });
}
