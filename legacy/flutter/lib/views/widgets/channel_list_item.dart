import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';
import 'package:shimmer/shimmer.dart';

import '../../models/channel.dart';
import '../../theme/app_theme.dart';
import 'alma_surface.dart';

class ChannelListItem extends StatelessWidget {
  final Channel channel;
  final bool isFavorite;
  final bool isSelected;
  final VoidCallback onTap;
  final VoidCallback onLongPress;
  final VoidCallback onFavoriteToggle;

  const ChannelListItem({
    super.key,
    required this.channel,
    required this.isFavorite,
    required this.isSelected,
    required this.onTap,
    required this.onLongPress,
    required this.onFavoriteToggle,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = context.palette;

    return AlmaSurface(
      margin: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.xxs,
      ),
      radius: AppRadius.row,
      color: isSelected ? palette.sel : palette.card,
      borderColor:
          isSelected ? palette.primary.withValues(alpha: 0.42) : palette.border,
      onTap: onTap,
      onLongPress: onLongPress,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.sm,
        vertical: AppSpacing.sm,
      ),
      child: Row(
        children: [
          _buildLeading(context),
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
                    fontWeight: isSelected ? FontWeight.w500 : FontWeight.w400,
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
          if (isSelected)
            SizedBox(
              width: AppMetrics.hitTarget,
              height: AppMetrics.hitTarget,
              child: Icon(
                Icons.check_rounded,
                size: 18,
                color: palette.primary,
              ),
            )
          else
            IconButton(
              icon: Icon(
                isFavorite
                    ? Icons.favorite_rounded
                    : Icons.favorite_border_rounded,
                size: 18,
                color: isFavorite ? palette.primary : palette.mutedForeground,
              ),
              onPressed: onFavoriteToggle,
              tooltip:
                  isFavorite ? 'Remove from favorites' : 'Add to favorites',
              constraints: const BoxConstraints.tightFor(
                width: AppMetrics.hitTarget,
                height: AppMetrics.hitTarget,
              ),
              padding: EdgeInsets.zero,
            ),
        ],
      ),
    );
  }

  Widget _buildLeading(BuildContext context) {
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
                placeholder: (context, url) => Shimmer.fromColors(
                  baseColor: palette.secondary,
                  highlightColor: palette.accent,
                  child: ColoredBox(color: palette.secondary),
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
}
