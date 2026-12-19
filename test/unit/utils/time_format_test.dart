import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/utils/time_format.dart';

void main() {
  final now = DateTime(2026, 12, 19, 12);

  test('returns Just now for a just-watched channel', () {
    expect(
      formatRelativeTime(now.subtract(const Duration(seconds: 30)), now: now),
      'Just now',
    );
    expect(formatRelativeTime(now.add(const Duration(minutes: 5)), now: now),
        'Just now');
  });

  test('uses minutes and hours inside the first day', () {
    expect(
      formatRelativeTime(now.subtract(const Duration(minutes: 59)), now: now),
      '59 min ago',
    );
    expect(
      formatRelativeTime(now.subtract(const Duration(minutes: 60)), now: now),
      '1 hr ago',
    );
    expect(
      formatRelativeTime(now.subtract(const Duration(hours: 23, minutes: 59)),
          now: now),
      '23 hr ago',
    );
  });

  test('uses Yesterday and a calendar date after that', () {
    expect(
      formatRelativeTime(now.subtract(const Duration(hours: 24)), now: now),
      'Yesterday',
    );
    expect(
      formatRelativeTime(now.subtract(const Duration(days: 2)), now: now),
      'Dec 17, 2026',
    );
  });
}
