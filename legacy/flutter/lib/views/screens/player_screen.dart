import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:chewie/chewie.dart';
import '../../viewmodels/player_viewmodel.dart';
import '../../models/channel.dart';
import '../../services/player_service.dart';
import '../../theme/app_theme.dart';

class PlayerScreen extends StatefulWidget {
  final Channel channel;

  const PlayerScreen({super.key, required this.channel});

  @override
  State<PlayerScreen> createState() => _PlayerScreenState();
}

class _PlayerScreenState extends State<PlayerScreen> {
  PlayerViewModel? _playerViewModel;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        _playerViewModel = context.read<PlayerViewModel>();
        _playerViewModel!.playChannel(widget.channel);
      }
    });
  }

  @override
  void dispose() {
    try {
      _playerViewModel?.stop();
    } catch (_) {
      // Ignore stop errors during dispose
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Consumer<PlayerViewModel>(
      builder: (context, viewModel, child) {
        return Scaffold(
          backgroundColor: Colors.black,
          appBar: AppBar(
            title: Text(
              widget.channel.name,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(
                color: Color(0xFFEDEDF1),
                fontSize: 13,
                fontWeight: FontWeight.w500,
              ),
            ),
            backgroundColor: Colors.black,
            elevation: 0,
            surfaceTintColor: Colors.transparent,
            centerTitle: false,
            iconTheme: const IconThemeData(color: Color(0xFFEDEDF1), size: 20),
            leading: IconButton(
              icon: const Icon(Icons.arrow_back),
              onPressed: () => Navigator.pop(context),
            ),
          ),
          body: Stack(
            children: [
              // Main Player Area
              Center(child: _buildPlayerWidget(viewModel)),

              // Loading
              if (viewModel.state == PlayerState.preparing ||
                  viewModel.state == PlayerState.idle)
                _buildConnectingOverlay(),

              // Reconnecting Overlay (Non-blocking)
              if (viewModel.isRetrying) _buildReconnectOverlay(viewModel),

              // Fatal Error Overlay (With Escape Buttons)
              if (viewModel.error != null &&
                  viewModel.state == PlayerState.error &&
                  !viewModel.isRetrying)
                _buildErrorOverlay(viewModel),
            ],
          ),
        );
      },
    );
  }

  Widget _buildPlayerWidget(PlayerViewModel viewModel) {
    if (viewModel.chewieController != null &&
        (viewModel.state == PlayerState.playing ||
            viewModel.state == PlayerState.paused ||
            viewModel.state == PlayerState.retrying)) {
      return Chewie(controller: viewModel.chewieController!);
    }
    return const SizedBox.shrink();
  }

  Widget _buildReconnectOverlay(PlayerViewModel viewModel) {
    const softPalette = AlmaPalette.softDark;
    return Container(
      color: const Color(0x9E000000),
      child: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const SizedBox(
              width: 28,
              height: 28,
              child: CircularProgressIndicator(
                strokeWidth: 2.5,
                color: Color(0xFFC6C8CE),
              ),
            ),
            const SizedBox(height: AppSpacing.md),
            Text(
              viewModel.error ?? 'Reconnecting...',
              textAlign: TextAlign.center,
              style: TextStyle(color: softPalette.foreground),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildConnectingOverlay() {
    final theme = Theme.of(context);
    return Container(
      color: Colors.black,
      width: double.infinity,
      height: double.infinity,
      child: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const SizedBox(
              width: 28,
              height: 28,
              child: CircularProgressIndicator(
                strokeWidth: 2.5,
                color: Color(0xFFC6C8CE),
              ),
            ),
            const SizedBox(height: AppSpacing.md),
            Text(
              'Connecting to ${widget.channel.name}...',
              textAlign: TextAlign.center,
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: theme.textTheme.titleMedium?.copyWith(
                color: const Color(0xFFEDEDF1),
              ),
            ),
            const SizedBox(height: AppSpacing.sm),
            TextButton(
              onPressed: () => Navigator.pop(context),
              style: TextButton.styleFrom(
                foregroundColor: const Color(0xFFB9B9C1),
              ),
              child: const Text('Cancel'),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildErrorOverlay(PlayerViewModel viewModel) {
    const palette = AlmaPalette.dark;
    return Container(
      color: const Color(0xE6000000),
      width: double.infinity,
      height: double.infinity,
      child: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpacing.xxl),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 48,
                height: 48,
                decoration: BoxDecoration(
                  color: palette.destructive.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(AppRadius.card),
                  border: Border.all(color: palette.border),
                ),
                child: Icon(
                  Icons.error_outline_rounded,
                  size: 24,
                  color: palette.destructive,
                ),
              ),
              const SizedBox(height: AppSpacing.lg),
              Text(
                'Playback Error',
                style: Theme.of(
                  context,
                ).textTheme.titleLarge?.copyWith(color: palette.foreground),
              ),
              const SizedBox(height: AppSpacing.sm),
              Text(
                viewModel.error ?? 'Connection failed',
                textAlign: TextAlign.center,
                style: TextStyle(color: palette.mutedForeground),
              ),
              const SizedBox(height: AppSpacing.xl),

              // PRIMARY ESCAPE PATH
              FilledButton.icon(
                onPressed: () => viewModel.playChannel(widget.channel),
                icon: const Icon(Icons.refresh_rounded, size: 18),
                label: const Text('Retry Playback'),
                style: FilledButton.styleFrom(
                  minimumSize: const Size(200, 40),
                  backgroundColor: palette.primary,
                  foregroundColor: palette.primaryForeground,
                ),
              ),
              const SizedBox(height: AppSpacing.sm),
              OutlinedButton.icon(
                onPressed: () => Navigator.pop(context),
                icon: const Icon(Icons.arrow_back_rounded, size: 18),
                label: const Text('Back to List'),
                style: OutlinedButton.styleFrom(
                  minimumSize: const Size(200, 40),
                  foregroundColor: palette.foreground,
                  side: BorderSide(color: palette.border),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
