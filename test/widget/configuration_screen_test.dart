import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:iptv_player/models/configuration.dart';
import 'package:iptv_player/theme/app_theme.dart';
import 'package:iptv_player/views/screens/configuration_screen.dart';

void main() {
  testWidgets('source types all stay visible at 360 px', (tester) async {
    tester.view.physicalSize = const Size(360, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await tester.pumpWidget(
      MaterialApp(theme: AppTheme.light, home: const ConfigurationScreen()),
    );
    await tester.pumpAndSettle();

    expect(find.byType(ChoiceChip), findsNWidgets(4));
    for (final label in ['URL', 'File', 'Xtream', 'Direct']) {
      expect(find.text(label), findsOneWidget);
    }
    expect(find.byType(SegmentedButton<ConfigType>), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('wide layout uses a segmented control and a filled save button',
      (tester) async {
    tester.view.physicalSize = const Size(900, 760);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    await tester.pumpWidget(
      MaterialApp(theme: AppTheme.light, home: const ConfigurationScreen()),
    );
    await tester.pumpAndSettle();

    expect(find.byType(SegmentedButton<ConfigType>), findsOneWidget);
    expect(find.widgetWithText(FilledButton, 'Save & Add'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
