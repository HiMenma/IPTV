import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

abstract final class AppRadius {
  static const double base = 6;
  static const double row = 7;
  static const double sm = 6;
  static const double md = 10;
  static const double card = 12;
  static const double pop = 11;
  static const double lg = 12;
}

abstract final class AppSpacing {
  static const double xxs = 2;
  static const double xs = 4;
  static const double sm = 8;
  static const double md = 12;
  static const double lg = 16;
  static const double xl = 24;
  static const double xxl = 32;
}

abstract final class AppMetrics {
  static const double rowHeight = 30;
  static const double navSubHeight = 28;
  static const double iconButtonVisual = 26;
  static const double hitTarget = 40;
  static const double scrollbarSize = 8;
}

abstract final class AppMotion {
  static const Duration press = Duration(milliseconds: 180);
  static const Duration interactive = Duration(milliseconds: 240);
  static const Duration snappy = Duration(milliseconds: 280);
  static const Duration settle = Duration(milliseconds: 360);
  static const Duration pop = Duration(milliseconds: 300);
  static const Duration enter = Duration(milliseconds: 180);

  static const Curve enterCurve = Cubic(0.23, 1.0, 0.32, 1.0);
  static const Curve pressCurve = Cubic(0.2, 0.8, 0.2, 1.0);
  static const Curve snappyCurve = Cubic(0.2, 0.0, 0.0, 1.0);
  static const Curve settleCurve = Cubic(0.22, 1.0, 0.36, 1.0);

  static Duration resolve(BuildContext context, Duration duration) =>
      MediaQuery.disableAnimationsOf(context) ? Duration.zero : duration;
}

class AlmaPalette extends ThemeExtension<AlmaPalette> {
  final Color background;
  final Color foreground;
  final Color card;
  final Color cardForeground;
  final Color popover;
  final Color popoverForeground;
  final Color primary;
  final Color primaryForeground;
  final Color secondary;
  final Color secondaryForeground;
  final Color accent;
  final Color accentForeground;
  final Color muted;
  final Color mutedForeground;
  final Color destructive;
  final Color border;
  final Color input;
  final Color ring;
  final Color sidebar;
  final Color sidebarForeground;
  final Color sidebarAccent;
  final Color sidebarAccentForeground;
  final Color sidebarBorder;
  final Color scrollbar;
  final Color sel;
  final Color cardEdge;
  final Color rowForeground;
  final Color codeBlockBg;
  final Color codeBlockEdge;
  final Color composerBg;
  final Color success;
  final List<BoxShadow> cardShadows;
  final List<BoxShadow> popoverShadows;

  const AlmaPalette({
    required this.background,
    required this.foreground,
    required this.card,
    required this.cardForeground,
    required this.popover,
    required this.popoverForeground,
    required this.primary,
    required this.primaryForeground,
    required this.secondary,
    required this.secondaryForeground,
    required this.accent,
    required this.accentForeground,
    required this.muted,
    required this.mutedForeground,
    required this.destructive,
    required this.border,
    required this.input,
    required this.ring,
    required this.sidebar,
    required this.sidebarForeground,
    required this.sidebarAccent,
    required this.sidebarAccentForeground,
    required this.sidebarBorder,
    required this.scrollbar,
    required this.sel,
    required this.cardEdge,
    required this.rowForeground,
    required this.codeBlockBg,
    required this.codeBlockEdge,
    required this.composerBg,
    required this.success,
    required this.cardShadows,
    required this.popoverShadows,
  });

  bool get isLight => background.computeLuminance() > 0.5;

  Color get popoverSurface => popover.withValues(alpha: isLight ? 0.94 : 0.96);

  static const light = AlmaPalette(
    background: Color(0xFFF4F4F6),
    foreground: Color(0xFF1C1C21),
    card: Color(0xFFFFFFFF),
    cardForeground: Color(0xFF1C1C21),
    popover: Color(0xFFFFFFFF),
    popoverForeground: Color(0xFF1C1C21),
    primary: Color(0xFF45474E),
    primaryForeground: Color(0xFFFFFFFF),
    secondary: Color(0xFFF1F1F4),
    secondaryForeground: Color(0xFF4B4B53),
    accent: Color(0xFFE9E9EE),
    accentForeground: Color(0xFF1C1C21),
    muted: Color(0xFFF1F1F4),
    mutedForeground: Color(0xFF85858D),
    destructive: Color(0xFFD64545),
    border: Color(0xFFE3E3E8),
    input: Color(0xFFE3E3E8),
    ring: Color(0xFF45474E),
    sidebar: Color(0xFFF4F4F6),
    sidebarForeground: Color(0xFF4B4B53),
    sidebarAccent: Color(0xFFFFFFFF),
    sidebarAccentForeground: Color(0xFF1C1C21),
    sidebarBorder: Color(0xFFE3E3E8),
    scrollbar: Color(0xFFB9B9C2),
    sel: Color(0xFFECECEF),
    cardEdge: Color(0xFFE3E3E8),
    rowForeground: Color(0xFF4B4B53),
    codeBlockBg: Color(0xFFF9F9FB),
    codeBlockEdge: Color(0xFFECECF0),
    composerBg: Color(0xFFFFFFFF),
    success: Color(0xFF62846D),
    cardShadows: <BoxShadow>[],
    popoverShadows: [
      BoxShadow(color: Color(0x2914161E), blurRadius: 24, offset: Offset(0, 8)),
    ],
  );

  static const dark = AlmaPalette(
    background: Color(0xFF1A1A1E),
    foreground: Color(0xFFEDEDF1),
    card: Color(0xFF232327),
    cardForeground: Color(0xFFEDEDF1),
    popover: Color(0xFF26262B),
    popoverForeground: Color(0xFFEDEDF1),
    primary: Color(0xFFC6C8CE),
    primaryForeground: Color(0xFF17181B),
    secondary: Color(0xFF2D2D33),
    secondaryForeground: Color(0xFFB9B9C1),
    accent: Color(0xFF36363D),
    accentForeground: Color(0xFFEDEDF1),
    muted: Color(0xFF2D2D33),
    mutedForeground: Color(0xFF8B8B94),
    destructive: Color(0xFFF28B82),
    border: Color(0xFF333339),
    input: Color(0xFF333339),
    ring: Color(0xFFC6C8CE),
    sidebar: Color(0xFF1A1A1E),
    sidebarForeground: Color(0xFFB9B9C1),
    sidebarAccent: Color(0xFF232327),
    sidebarAccentForeground: Color(0xFFEDEDF1),
    sidebarBorder: Color(0xFF333339),
    scrollbar: Color(0xFF56565F),
    sel: Color(0xFF2F3035),
    cardEdge: Color(0xFF333339),
    rowForeground: Color(0xFFB9B9C1),
    codeBlockBg: Color(0xFF1F1F23),
    codeBlockEdge: Color(0xFF2C2C32),
    composerBg: Color(0xFF232327),
    success: Color(0xFF8DB19A),
    cardShadows: [
      BoxShadow(color: Color(0x4D000000), blurRadius: 2, offset: Offset(0, 1)),
    ],
    popoverShadows: [
      BoxShadow(
          color: Color(0x8C000000), blurRadius: 32, offset: Offset(0, 12)),
    ],
  );

  static const softDark = AlmaPalette(
    background: Color(0xFF222226),
    foreground: Color(0xFFE2E2E7),
    card: Color(0xFF2A2A2F),
    cardForeground: Color(0xFFE2E2E7),
    popover: Color(0xFF2D2D33),
    popoverForeground: Color(0xFFE2E2E7),
    primary: Color(0xFFC6C8CE),
    primaryForeground: Color(0xFF17181B),
    secondary: Color(0xFF34343A),
    secondaryForeground: Color(0xFFB9B9C1),
    accent: Color(0xFF3C3C43),
    accentForeground: Color(0xFFE2E2E7),
    muted: Color(0xFF34343A),
    mutedForeground: Color(0xFF96969F),
    destructive: Color(0xFFF28B82),
    border: Color(0xFF3A3A41),
    input: Color(0xFF3A3A41),
    ring: Color(0xFFC6C8CE),
    sidebar: Color(0xFF222226),
    sidebarForeground: Color(0xFFB9B9C1),
    sidebarAccent: Color(0xFF2A2A2F),
    sidebarAccentForeground: Color(0xFFE2E2E7),
    sidebarBorder: Color(0xFF3A3A41),
    scrollbar: Color(0xFF5C5C66),
    sel: Color(0xFF37373D),
    cardEdge: Color(0xFF3A3A41),
    rowForeground: Color(0xFFB9B9C1),
    codeBlockBg: Color(0xFF26262B),
    codeBlockEdge: Color(0xFF34343A),
    composerBg: Color(0xFF2A2A2F),
    success: Color(0xFF8DB19A),
    cardShadows: [
      BoxShadow(color: Color(0x40000000), blurRadius: 2, offset: Offset(0, 1)),
    ],
    popoverShadows: [
      BoxShadow(
          color: Color(0x8C000000), blurRadius: 32, offset: Offset(0, 12)),
    ],
  );

  @override
  AlmaPalette copyWith({
    Color? background,
    Color? foreground,
    Color? card,
    Color? cardForeground,
    Color? popover,
    Color? popoverForeground,
    Color? primary,
    Color? primaryForeground,
    Color? secondary,
    Color? secondaryForeground,
    Color? accent,
    Color? accentForeground,
    Color? muted,
    Color? mutedForeground,
    Color? destructive,
    Color? border,
    Color? input,
    Color? ring,
    Color? sidebar,
    Color? sidebarForeground,
    Color? sidebarAccent,
    Color? sidebarAccentForeground,
    Color? sidebarBorder,
    Color? scrollbar,
    Color? sel,
    Color? cardEdge,
    Color? rowForeground,
    Color? codeBlockBg,
    Color? codeBlockEdge,
    Color? composerBg,
    Color? success,
    List<BoxShadow>? cardShadows,
    List<BoxShadow>? popoverShadows,
  }) {
    return AlmaPalette(
      background: background ?? this.background,
      foreground: foreground ?? this.foreground,
      card: card ?? this.card,
      cardForeground: cardForeground ?? this.cardForeground,
      popover: popover ?? this.popover,
      popoverForeground: popoverForeground ?? this.popoverForeground,
      primary: primary ?? this.primary,
      primaryForeground: primaryForeground ?? this.primaryForeground,
      secondary: secondary ?? this.secondary,
      secondaryForeground: secondaryForeground ?? this.secondaryForeground,
      accent: accent ?? this.accent,
      accentForeground: accentForeground ?? this.accentForeground,
      muted: muted ?? this.muted,
      mutedForeground: mutedForeground ?? this.mutedForeground,
      destructive: destructive ?? this.destructive,
      border: border ?? this.border,
      input: input ?? this.input,
      ring: ring ?? this.ring,
      sidebar: sidebar ?? this.sidebar,
      sidebarForeground: sidebarForeground ?? this.sidebarForeground,
      sidebarAccent: sidebarAccent ?? this.sidebarAccent,
      sidebarAccentForeground:
          sidebarAccentForeground ?? this.sidebarAccentForeground,
      sidebarBorder: sidebarBorder ?? this.sidebarBorder,
      scrollbar: scrollbar ?? this.scrollbar,
      sel: sel ?? this.sel,
      cardEdge: cardEdge ?? this.cardEdge,
      rowForeground: rowForeground ?? this.rowForeground,
      codeBlockBg: codeBlockBg ?? this.codeBlockBg,
      codeBlockEdge: codeBlockEdge ?? this.codeBlockEdge,
      composerBg: composerBg ?? this.composerBg,
      success: success ?? this.success,
      cardShadows: cardShadows ?? this.cardShadows,
      popoverShadows: popoverShadows ?? this.popoverShadows,
    );
  }

  @override
  AlmaPalette lerp(covariant AlmaPalette? other, double t) {
    if (other is! AlmaPalette) return this;
    Color l(Color a, Color b) => Color.lerp(a, b, t)!;
    return AlmaPalette(
      background: l(background, other.background),
      foreground: l(foreground, other.foreground),
      card: l(card, other.card),
      cardForeground: l(cardForeground, other.cardForeground),
      popover: l(popover, other.popover),
      popoverForeground: l(popoverForeground, other.popoverForeground),
      primary: l(primary, other.primary),
      primaryForeground: l(primaryForeground, other.primaryForeground),
      secondary: l(secondary, other.secondary),
      secondaryForeground: l(secondaryForeground, other.secondaryForeground),
      accent: l(accent, other.accent),
      accentForeground: l(accentForeground, other.accentForeground),
      muted: l(muted, other.muted),
      mutedForeground: l(mutedForeground, other.mutedForeground),
      destructive: l(destructive, other.destructive),
      border: l(border, other.border),
      input: l(input, other.input),
      ring: l(ring, other.ring),
      sidebar: l(sidebar, other.sidebar),
      sidebarForeground: l(sidebarForeground, other.sidebarForeground),
      sidebarAccent: l(sidebarAccent, other.sidebarAccent),
      sidebarAccentForeground: l(
        sidebarAccentForeground,
        other.sidebarAccentForeground,
      ),
      sidebarBorder: l(sidebarBorder, other.sidebarBorder),
      scrollbar: l(scrollbar, other.scrollbar),
      sel: l(sel, other.sel),
      cardEdge: l(cardEdge, other.cardEdge),
      rowForeground: l(rowForeground, other.rowForeground),
      codeBlockBg: l(codeBlockBg, other.codeBlockBg),
      codeBlockEdge: l(codeBlockEdge, other.codeBlockEdge),
      composerBg: l(composerBg, other.composerBg),
      success: l(success, other.success),
      cardShadows: t < 0.5 ? cardShadows : other.cardShadows,
      popoverShadows: t < 0.5 ? popoverShadows : other.popoverShadows,
    );
  }

  static AlmaPalette of(BuildContext context) =>
      Theme.of(context).extension<AlmaPalette>() ?? light;
}

abstract final class AppTheme {
  static AlmaPalette paletteOf(BuildContext context) => AlmaPalette.of(context);

  static ThemeData get light => _build(AlmaPalette.light);
  static ThemeData get dark => _build(AlmaPalette.dark);
  static ThemeData get softDark => _build(AlmaPalette.softDark);

  static ThemeData _build(AlmaPalette palette) {
    final isLight = palette.isLight;
    final scheme = ColorScheme(
      brightness: isLight ? Brightness.light : Brightness.dark,
      primary: palette.primary,
      onPrimary: palette.primaryForeground,
      primaryContainer: palette.sel,
      onPrimaryContainer: palette.foreground,
      secondary: palette.secondary,
      onSecondary: palette.secondaryForeground,
      secondaryContainer: palette.sel,
      onSecondaryContainer: palette.foreground,
      tertiary: palette.primary,
      onTertiary: palette.primaryForeground,
      error: palette.destructive,
      onError: isLight ? palette.card : palette.primaryForeground,
      errorContainer: palette.muted,
      onErrorContainer: palette.destructive,
      surface: palette.background,
      onSurface: palette.foreground,
      onSurfaceVariant: palette.secondaryForeground,
      surfaceDim: isLight ? palette.secondary : palette.background,
      surfaceBright: palette.card,
      surfaceContainerLowest: isLight ? palette.secondary : palette.background,
      surfaceContainerLow: palette.sidebar,
      surfaceContainer: palette.card,
      surfaceContainerHigh: palette.secondary,
      surfaceContainerHighest: palette.accent,
      outline: palette.border,
      outlineVariant: palette.border,
      shadow: Colors.black,
      scrim: const Color(0x8A000000),
      inverseSurface: palette.foreground,
      onInverseSurface: palette.background,
      inversePrimary: palette.primary,
      surfaceTint: Colors.transparent,
    );

    final base = ThemeData(
      brightness: scheme.brightness,
      useMaterial3: true,
      colorScheme: scheme,
      extensions: <ThemeExtension<dynamic>>[palette],
      splashFactory: NoSplash.splashFactory,
    );

    final textTheme = TextTheme(
      displayLarge: _text(13, FontWeight.w500, palette.foreground),
      displayMedium: _text(13, FontWeight.w500, palette.foreground),
      displaySmall: _text(13, FontWeight.w500, palette.foreground),
      headlineLarge: _text(13, FontWeight.w500, palette.foreground),
      headlineMedium: _text(13, FontWeight.w500, palette.foreground),
      headlineSmall: _text(13, FontWeight.w500, palette.foreground),
      titleLarge: _text(13, FontWeight.w500, palette.foreground),
      titleMedium: _text(13, FontWeight.w500, palette.rowForeground),
      titleSmall: _text(12.5, FontWeight.w500, palette.rowForeground),
      bodyLarge: _text(13, FontWeight.w400, palette.foreground),
      bodyMedium: _text(13, FontWeight.w400, palette.foreground),
      bodySmall: _text(11.5, FontWeight.w400, palette.mutedForeground),
      labelLarge: _text(12.5, FontWeight.w500, palette.foreground),
      labelMedium: _text(11.5, FontWeight.w400, palette.rowForeground),
      labelSmall: _text(11, FontWeight.w500, palette.mutedForeground),
    );

    final cardShape = RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(AppRadius.card),
      side: BorderSide(color: palette.border),
    );

    final fieldBorder = OutlineInputBorder(
      borderRadius: BorderRadius.circular(AppRadius.row),
      borderSide: BorderSide(color: palette.input),
    );

    final menuShape = RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(AppRadius.pop),
      side: BorderSide(color: palette.border),
    );

    final chipShape = RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(AppRadius.row),
    );

    WidgetStateProperty<Color?> neutralOverlay(Color foreground) =>
        WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) return null;
          if (states.contains(WidgetState.pressed)) {
            return foreground.withValues(alpha: 0.10);
          }
          if (states.contains(WidgetState.hovered) ||
              states.contains(WidgetState.focused)) {
            return palette.muted;
          }
          return null;
        });

    return base.copyWith(
      scaffoldBackgroundColor: palette.background,
      canvasColor: palette.background,
      cardColor: palette.card,
      dividerColor: palette.border,
      focusColor: palette.muted,
      hoverColor: palette.muted,
      highlightColor: palette.primary.withValues(alpha: 0.10),
      shadowColor: Colors.black.withValues(alpha: isLight ? 0.07 : 0.30),
      textTheme: textTheme,
      primaryTextTheme: textTheme,
      iconTheme: IconThemeData(color: palette.rowForeground, size: 20),
      primaryIconTheme: IconThemeData(
        color: palette.primaryForeground,
        size: 20,
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: palette.background,
        foregroundColor: palette.foreground,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        scrolledUnderElevation: 0,
        centerTitle: false,
        titleSpacing: AppSpacing.lg,
        titleTextStyle: textTheme.titleLarge,
        toolbarHeight: 52,
        iconTheme: IconThemeData(color: palette.foreground, size: 20),
        systemOverlayStyle:
            isLight ? SystemUiOverlayStyle.dark : SystemUiOverlayStyle.light,
      ),
      cardTheme: CardThemeData(
        color: palette.card,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        margin: EdgeInsets.zero,
        clipBehavior: Clip.antiAlias,
        shadowColor: palette.cardShadows.isEmpty
            ? Colors.transparent
            : palette.cardShadows.first.color,
        shape: cardShape,
      ),
      inputDecorationTheme: InputDecorationThemeData(
        filled: true,
        fillColor: palette.secondary,
        hintStyle:
            textTheme.bodySmall?.copyWith(color: palette.mutedForeground),
        labelStyle: textTheme.labelMedium,
        floatingLabelStyle: textTheme.labelMedium?.copyWith(
          color: palette.primary,
        ),
        prefixIconColor: palette.mutedForeground,
        suffixIconColor: palette.mutedForeground,
        contentPadding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.md,
          vertical: AppSpacing.sm,
        ),
        border: fieldBorder,
        enabledBorder: fieldBorder,
        disabledBorder: fieldBorder.copyWith(
          borderSide: BorderSide(color: palette.border.withValues(alpha: 0.6)),
        ),
        focusedBorder: fieldBorder.copyWith(
          borderSide: BorderSide(color: palette.ring, width: 1.5),
        ),
        errorBorder: fieldBorder.copyWith(
          borderSide: BorderSide(color: palette.destructive),
        ),
        focusedErrorBorder: fieldBorder.copyWith(
          borderSide: BorderSide(color: palette.destructive, width: 1.5),
        ),
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          backgroundColor: palette.primary,
          foregroundColor: palette.primaryForeground,
          disabledBackgroundColor: palette.secondary,
          disabledForegroundColor: palette.mutedForeground,
          minimumSize: const Size(0, 40),
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.row),
          ),
          elevation: 0,
          textStyle: textTheme.labelLarge,
        ).copyWith(overlayColor: neutralOverlay(palette.primaryForeground)),
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          backgroundColor: palette.card,
          foregroundColor: palette.foreground,
          minimumSize: const Size(0, 40),
          elevation: 0,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.row),
            side: BorderSide(color: palette.border),
          ),
          textStyle: textTheme.labelLarge,
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: palette.foreground,
          minimumSize: const Size(0, 40),
          side: BorderSide(color: palette.border),
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.row),
          ),
          textStyle: textTheme.labelLarge,
        ).copyWith(overlayColor: neutralOverlay(palette.foreground)),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: palette.rowForeground,
          minimumSize: const Size(0, AppMetrics.hitTarget),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.row),
          ),
          textStyle: textTheme.labelLarge,
        ).copyWith(overlayColor: neutralOverlay(palette.foreground)),
      ),
      iconButtonTheme: IconButtonThemeData(
        style: IconButton.styleFrom(
          foregroundColor: palette.rowForeground,
          minimumSize: const Size(
            AppMetrics.hitTarget,
            AppMetrics.hitTarget,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.row),
          ),
        ).copyWith(overlayColor: neutralOverlay(palette.foreground)),
      ),
      chipTheme: ChipThemeData(
        backgroundColor: palette.card,
        selectedColor: palette.sel,
        disabledColor: palette.muted,
        checkmarkColor: palette.foreground,
        labelStyle: textTheme.labelMedium?.copyWith(color: palette.foreground),
        secondaryLabelStyle: textTheme.labelMedium?.copyWith(
          color: palette.foreground,
          fontWeight: FontWeight.w500,
        ),
        side: BorderSide(color: palette.border),
        shape: chipShape,
        selectedShadowColor: Colors.transparent,
        elevation: 0,
        pressElevation: 0,
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.sm),
        labelPadding: const EdgeInsets.symmetric(horizontal: AppSpacing.xs),
      ),
      segmentedButtonTheme: SegmentedButtonThemeData(
        style: ButtonStyle(
          backgroundColor: WidgetStateProperty.resolveWith((states) {
            if (states.contains(WidgetState.selected)) return palette.sel;
            if (states.contains(WidgetState.hovered)) return palette.muted;
            return palette.card;
          }),
          foregroundColor: WidgetStatePropertyAll(palette.foreground),
          side: WidgetStatePropertyAll(BorderSide(color: palette.border)),
          shape: WidgetStatePropertyAll(
            RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(AppRadius.row),
            ),
          ),
          textStyle: WidgetStatePropertyAll(textTheme.labelLarge),
          minimumSize: const WidgetStatePropertyAll(Size(0, 40)),
        ),
      ),
      popupMenuTheme: PopupMenuThemeData(
        color: palette.popoverSurface,
        surfaceTintColor: Colors.transparent,
        elevation: isLight ? 2 : 4,
        shadowColor: palette.popoverShadows.first.color,
        shape: menuShape,
        textStyle: textTheme.labelLarge,
        menuPadding: const EdgeInsets.all(AppSpacing.xs),
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: palette.card,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.card),
          side: BorderSide(color: palette.border),
        ),
        titleTextStyle: textTheme.titleLarge,
        contentTextStyle: textTheme.bodyMedium,
      ),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: palette.card,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        modalElevation: 0,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(
            top: Radius.circular(AppRadius.card),
          ),
        ),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: palette.popover,
        contentTextStyle: textTheme.bodyMedium,
        actionTextColor: palette.primary,
        behavior: SnackBarBehavior.floating,
        elevation: isLight ? 1 : 3,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.row),
          side: BorderSide(color: palette.border),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: palette.sidebar,
        surfaceTintColor: Colors.transparent,
        height: 64,
        indicatorColor: palette.sidebarAccent,
        indicatorShape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.row),
          side: BorderSide(
            color: isLight
                ? palette.border
                : palette.foreground.withValues(alpha: 0.14),
          ),
        ),
        iconTheme: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return IconThemeData(
            color: selected ? palette.foreground : palette.rowForeground,
            size: 20,
          );
        }),
        labelTextStyle: WidgetStateProperty.resolveWith((states) {
          final selected = states.contains(WidgetState.selected);
          return textTheme.labelMedium?.copyWith(
            fontWeight: selected ? FontWeight.w500 : FontWeight.w400,
            color: selected ? palette.foreground : palette.rowForeground,
          );
        }),
      ),
      navigationRailTheme: NavigationRailThemeData(
        backgroundColor: palette.sidebar,
        indicatorColor: palette.sidebarAccent,
        indicatorShape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.row),
          side: BorderSide(
            color: isLight
                ? palette.border
                : palette.foreground.withValues(alpha: 0.14),
          ),
        ),
        selectedIconTheme: IconThemeData(
          color: palette.foreground,
          size: 20,
        ),
        unselectedIconTheme: IconThemeData(
          color: palette.rowForeground,
          size: 20,
        ),
        selectedLabelTextStyle: textTheme.labelMedium?.copyWith(
          fontWeight: FontWeight.w500,
          color: palette.foreground,
        ),
        unselectedLabelTextStyle: textTheme.labelMedium?.copyWith(
          fontWeight: FontWeight.w400,
          color: palette.rowForeground,
        ),
      ),
      dividerTheme: DividerThemeData(
        color: palette.border,
        space: 1,
        thickness: 1,
      ),
      listTileTheme: ListTileThemeData(
        iconColor: palette.rowForeground,
        textColor: palette.foreground,
        titleTextStyle: textTheme.titleMedium,
        subtitleTextStyle: textTheme.bodySmall,
        contentPadding: const EdgeInsets.symmetric(horizontal: AppSpacing.md),
        minVerticalPadding: AppSpacing.xs,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.row),
        ),
      ),
      progressIndicatorTheme: ProgressIndicatorThemeData(
        color: palette.primary,
        linearTrackColor: palette.secondary,
        circularTrackColor: palette.secondary,
      ),
      sliderTheme: base.sliderTheme.copyWith(
        activeTrackColor: palette.primary,
        thumbColor: palette.primary,
        inactiveTrackColor: palette.border,
      ),
      tooltipTheme: TooltipThemeData(
        decoration: BoxDecoration(
          color: palette.popover,
          borderRadius: BorderRadius.circular(AppRadius.base),
          border: Border.all(color: palette.border),
        ),
        textStyle: textTheme.labelSmall?.copyWith(color: palette.foreground),
        constraints: const BoxConstraints(maxWidth: 320),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
      ),
      scrollbarTheme: ScrollbarThemeData(
        thumbColor: WidgetStatePropertyAll(palette.scrollbar),
        trackColor: const WidgetStatePropertyAll(Colors.transparent),
        thickness: const WidgetStatePropertyAll(4),
        radius: const Radius.circular(AppRadius.base),
      ),
      pageTransitionsTheme: const PageTransitionsTheme(
        builders: <TargetPlatform, PageTransitionsBuilder>{
          TargetPlatform.android: FadeForwardsPageTransitionsBuilder(),
          TargetPlatform.iOS: CupertinoPageTransitionsBuilder(),
          TargetPlatform.macOS: CupertinoPageTransitionsBuilder(),
          TargetPlatform.linux: FadeUpwardsPageTransitionsBuilder(),
          TargetPlatform.windows: FadeUpwardsPageTransitionsBuilder(),
        },
      ),
      visualDensity: VisualDensity.standard,
    );
  }

  static TextStyle _text(double size, FontWeight weight, Color color) {
    return TextStyle(
      fontSize: size,
      fontWeight: weight,
      color: color,
      height: 1.45,
      letterSpacing: 0,
    );
  }
}

extension AppThemeContext on BuildContext {
  AlmaPalette get palette => AlmaPalette.of(this);
}
