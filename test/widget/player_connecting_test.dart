import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:provider/provider.dart';
import 'package:iptv_player/models/channel.dart';
import 'package:iptv_player/theme/app_theme.dart';
import 'package:iptv_player/viewmodels/player_viewmodel.dart';
import 'package:iptv_player/views/screens/player_screen.dart';

class _IdlePlayerViewModel extends PlayerViewModel {
  @override
  Future<void> playChannel(Channel channel) async {}

  @override
  Future<void> stop() async {}
}

void main() {
  testWidgets('connecting state names the channel and offers Cancel',
      (tester) async {
    final channel = Channel(
      id: 'cnn',
      name: 'CNN',
      streamUrl: 'https://example.com/cnn.m3u8',
      configId: 'config',
    );

    await tester.pumpWidget(
      ChangeNotifierProvider<PlayerViewModel>.value(
        value: _IdlePlayerViewModel(),
        child: MaterialApp(
          theme: AppTheme.dark,
          home: PlayerScreen(channel: channel),
        ),
      ),
    );
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 100));

    expect(find.text('Connecting to CNN...'), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
