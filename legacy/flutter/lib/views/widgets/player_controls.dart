import 'package:flutter/material.dart';

import '../../services/player_service.dart';
import '../../theme/app_theme.dart';

class PlayerControls extends StatelessWidget {
  final PlayerState playerState;
  final bool isFullscreen;
  final double volume;
  final VoidCallback onPlayPause;
  final VoidCallback onToggleFullscreen;
  final ValueChanged<double> onVolumeChanged;
  final VoidCallback? onPrevious;
  final VoidCallback? onNext;
  final bool showProgressBar;
  final double? progress;

  const PlayerControls({
    super.key,
    required this.playerState,
    required this.isFullscreen,
    required this.volume,
    required this.onPlayPause,
    required this.onToggleFullscreen,
    required this.onVolumeChanged,
    this.onPrevious,
    this.onNext,
    this.showProgressBar = false,
    this.progress,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [
            Colors.black.withValues(alpha: 0.78),
            Colors.black.withValues(alpha: 0.32),
            Colors.black.withValues(alpha: 0.78),
          ],
          stops: const [0.0, 0.48, 1.0],
        ),
      ),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          _buildTopControls(),
          _buildCenterControls(),
          _buildBottomControls(context),
        ],
      ),
    );
  }

  Widget _buildTopControls() {
    return Padding(
      padding: const EdgeInsets.all(AppSpacing.lg),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.end,
        children: [
          IconButton(
            icon: Icon(
              isFullscreen
                  ? Icons.fullscreen_exit_rounded
                  : Icons.fullscreen_rounded,
              color: Colors.white,
              size: 20,
            ),
            onPressed: onToggleFullscreen,
            tooltip: isFullscreen ? 'Exit fullscreen' : 'Enter fullscreen',
            constraints: const BoxConstraints.tightFor(
              width: AppMetrics.hitTarget,
              height: AppMetrics.hitTarget,
            ),
            style: IconButton.styleFrom(
              backgroundColor: Colors.black.withValues(alpha: 0.36),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(AppRadius.md),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildCenterControls() {
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        _buildSkipButton(
          icon: Icons.skip_previous_rounded,
          tooltip: 'Previous',
          onPressed: onPrevious,
        ),
        const SizedBox(width: AppSpacing.xl),
        IconButton(
          icon: Icon(_getPlayPauseIcon(), color: Colors.white, size: 34),
          onPressed: _canPlayPause() ? onPlayPause : null,
          tooltip: _getPlayPauseTooltip(),
          constraints: const BoxConstraints.tightFor(width: 52, height: 52),
          padding: EdgeInsets.zero,
          style: IconButton.styleFrom(
            backgroundColor: Colors.black.withValues(alpha: 0.44),
            disabledBackgroundColor: Colors.black.withValues(alpha: 0.24),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(AppRadius.card),
            ),
          ),
        ),
        const SizedBox(width: AppSpacing.xl),
        _buildSkipButton(
          icon: Icons.skip_next_rounded,
          tooltip: 'Next',
          onPressed: onNext,
        ),
      ],
    );
  }

  Widget _buildSkipButton({
    required IconData icon,
    required String tooltip,
    required VoidCallback? onPressed,
  }) {
    return IconButton(
      icon: Icon(
        icon,
        color: onPressed == null
            ? Colors.white.withValues(alpha: 0.38)
            : Colors.white,
        size: 26,
      ),
      onPressed: onPressed,
      tooltip: tooltip,
      constraints: const BoxConstraints.tightFor(
        width: AppMetrics.hitTarget,
        height: AppMetrics.hitTarget,
      ),
      padding: EdgeInsets.zero,
      style: IconButton.styleFrom(
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
      ),
    );
  }

  Widget _buildBottomControls(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (showProgressBar && progress != null)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.base),
              child: LinearProgressIndicator(
                value: progress,
                minHeight: 3,
                backgroundColor: Colors.white.withValues(alpha: 0.24),
                valueColor: const AlwaysStoppedAnimation<Color>(Colors.white),
              ),
            ),
          ),
        Padding(
          padding: const EdgeInsets.all(AppSpacing.lg),
          child: Row(
            children: [
              Icon(_getVolumeIcon(), color: Colors.white, size: 18),
              const SizedBox(width: AppSpacing.sm),
              Expanded(
                child: SliderTheme(
                  data: SliderTheme.of(context).copyWith(
                    trackHeight: 3,
                    overlayShape: const RoundSliderOverlayShape(
                      overlayRadius: 14,
                    ),
                    thumbShape: const RoundSliderThumbShape(
                      enabledThumbRadius: 6,
                    ),
                  ),
                  child: Slider(
                    value: volume,
                    min: 0.0,
                    max: 1.0,
                    onChanged: onVolumeChanged,
                    activeColor: Colors.white,
                    inactiveColor: Colors.white.withValues(alpha: 0.32),
                  ),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  IconData _getPlayPauseIcon() {
    switch (playerState) {
      case PlayerState.playing:
        return Icons.pause_rounded;
      case PlayerState.paused:
        return Icons.play_arrow_rounded;
      case PlayerState.retrying:
      case PlayerState.preparing:
      case PlayerState.prepared:
        return Icons.hourglass_empty_rounded;
      default:
        return Icons.play_arrow_rounded;
    }
  }

  String _getPlayPauseTooltip() {
    switch (playerState) {
      case PlayerState.playing:
        return 'Pause';
      case PlayerState.paused:
        return 'Resume';
      case PlayerState.retrying:
        return 'Retrying...';
      case PlayerState.preparing:
      case PlayerState.prepared:
        return 'Loading...';
      default:
        return 'Play';
    }
  }

  bool _canPlayPause() {
    return playerState == PlayerState.playing ||
        playerState == PlayerState.paused;
  }

  IconData _getVolumeIcon() {
    if (volume == 0) return Icons.volume_off_rounded;
    if (volume < 0.5) return Icons.volume_down_rounded;
    return Icons.volume_up_rounded;
  }
}
