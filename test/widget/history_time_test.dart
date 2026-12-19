import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:provider/provider.dart';
import 'package:iptv_player/models/channel.dart';
import 'package:iptv_player/models/history_entry.dart';
import 'package:iptv_player/theme/app_theme.dart';
import 'package:iptv_player/viewmodels/channel_viewmodel.dart';
import 'package:iptv_player/views/screens/history_screen.dart';

class _HistoryViewModel extends ChannelViewModel {
  final List<HistoryEntry> entries;

  _HistoryViewModel(this.entries);

  @override
  bool get isLoading => false;

  @override
  String? get error => null;

  @override
  List<HistoryEntry> get historyEntries => entries;

  @override
  Future<void> loadHistory() async {}
}

void main() {
  testWidgets('history row shows the watched time', (tester) async {
    final entry = HistoryEntry(
      channel: Channel(
        id: 'cnn',
        name: 'CNN',
        streamUrl: 'https://example.com/cnn.m3u8',
        category: 'News',
        configId: 'config',
      ),
      watchedAt: DateTime.now().subtract(const Duration(minutes: 5)),
    );

    await tester.pumpWidget(
      ChangeNotifierProvider<ChannelViewModel>.value(
        value: _HistoryViewModel([entry]),
        child: MaterialApp(
          theme: AppTheme.light,
          home: HistoryScreen(onBrowsePlaylists: () {}),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('CNN'), findsOneWidget);
    expect(find.text('5 min ago'), findsOneWidget);
  });
}
