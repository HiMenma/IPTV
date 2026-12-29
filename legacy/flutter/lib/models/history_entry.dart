import 'channel.dart';

/// A channel that was watched, with the time of the last view.
class HistoryEntry {
  final Channel channel;
  final DateTime watchedAt;

  const HistoryEntry({required this.channel, required this.watchedAt});
}
