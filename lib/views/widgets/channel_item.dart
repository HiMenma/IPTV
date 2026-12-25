import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';

import '../../models/channel.dart';
import '../../theme/app_theme.dart';
import 'alma_surface.dart';

class ChannelItem extends StatelessWidget {
  final Channel channel;
  final VoidCallback onTap;
  final VoidCallback? onLongPress;
  final bool isFavorite;
  final VoidCallback? onToggleFavorite;
  final bool showFavoriteButton;

  const ChannelItem({
    super.key,
    required this.channel,
    required this.onTap,
    this.onLongPress,
    this.isFavorite = false,
    this.onToggleFavorite,
    this.showFavoriteButton = true,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = context.palette;

    return AlmaSurface(
      margin: const EdgeInsets.symmetric(
        horizontal: AppSpacing.xs,
        vertical: AppSpacing.xxs,
      ),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.sm,
        vertical: AppSpacing.sm,
      ),
      onTap: onTap,
      onLongPress: onLongPress,
      child: Row(
        children: [
          _buildChannelLogo(context),
          const SizedBox(width: AppSpacing.md),
          Expanded(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  channel.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.titleMedium?.copyWith(
                    color: palette.foreground,
                  ),
                ),
                if (channel.category != null &&
                    channel.category!.isNotEmpty) ...[
                  const SizedBox(height: AppSpacing.xxs),
                  Text(
                    channel.category!,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: palette.mutedForeground,
                    ),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(width: AppSpacing.xs),
          _buildTrailing(context),
        ],
      ),
    );
  }

  Widget _buildChannelLogo(BuildContext context) {
    final palette = context.palette;
    const size = 42.0;
    final fallback = ColoredBox(
      color: palette.secondary,
      child: Center(
        child: Icon(
          Icons.tv_rounded,
          size: 20,
          color: palette.mutedForeground,
        ),
      ),
    );

    return ClipRRect(
      borderRadius: BorderRadius.circular(AppRadius.row),
      child: SizedBox(
        width: size,
        height: size,
        child: channel.logoUrl != null && channel.logoUrl!.isNotEmpty
            ? CachedNetworkImage(
                imageUrl: channel.logoUrl!,
                width: size,
                height: size,
                fit: BoxFit.contain,
                placeholder: (context, url) => ColoredBox(
                  color: palette.secondary,
                  child: Center(
                    child: SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(
                        strokeWidth: 1.5,
                        color: palette.mutedForeground,
                      ),
                    ),
                  ),
                ),
                errorWidget: (context, url, error) => fallback,
                maxHeightDiskCache: 200,
                maxWidthDiskCache: 200,
                memCacheHeight: 200,
                memCacheWidth: 200,
              )
            : fallback,
      ),
    );
  }

  Widget _buildTrailing(BuildContext context) {
    final palette = context.palette;

    if (!showFavoriteButton) {
      return IconButton(
        icon: Icon(
          Icons.play_arrow_rounded,
          size: 20,
          color: palette.rowForeground,
        ),
        onPressed: onTap,
        tooltip: 'Play',
        constraints: const BoxConstraints.tightFor(
          width: AppMetrics.hitTarget,
          height: AppMetrics.hitTarget,
        ),
        padding: EdgeInsets.zero,
      );
    }

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (onToggleFavorite != null)
          IconButton(
            icon: Icon(
              isFavorite
                  ? Icons.favorite_rounded
                  : Icons.favorite_border_rounded,
              size: 18,
              color: isFavorite ? palette.primary : palette.mutedForeground,
            ),
            onPressed: onToggleFavorite,
            tooltip: isFavorite ? 'Remove from favorites' : 'Add to favorites',
            constraints: const BoxConstraints.tightFor(
              width: AppMetrics.hitTarget,
              height: AppMetrics.hitTarget,
            ),
            padding: EdgeInsets.zero,
          ),
        IconButton(
          icon: Icon(
            Icons.play_arrow_rounded,
            size: 20,
            color: palette.rowForeground,
          ),
          onPressed: onTap,
          tooltip: 'Play',
          constraints: const BoxConstraints.tightFor(
            width: AppMetrics.hitTarget,
            height: AppMetrics.hitTarget,
          ),
          padding: EdgeInsets.zero,
        ),
      ],
    );
  }
}
