import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';
import 'package:shimmer/shimmer.dart';

import '../../models/channel.dart';
import '../../theme/app_theme.dart';
import 'alma_surface.dart';

class ChannelGridItem extends StatelessWidget {
  final Channel channel;
  final bool isFavorite;
  final bool isSelected;
  final VoidCallback onTap;
  final VoidCallback onLongPress;
  final VoidCallback onFavoriteToggle;

  const ChannelGridItem({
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
    final selectedBackground = Color.alphaBlend(
      palette.primary.withValues(alpha: 0.06),
      palette.card,
    );

    return AlmaSurface(
      radius: AppRadius.card,
      color: isSelected ? selectedBackground : palette.card,
      borderColor:
          isSelected ? palette.primary.withValues(alpha: 0.55) : palette.border,
      onTap: onTap,
      onLongPress: onLongPress,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(AppRadius.card),
        child: Stack(
          fit: StackFit.expand,
          children: [
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Expanded(
                  child: ColoredBox(
                    color: palette.secondary,
                    child: _buildLogo(context),
                  ),
                ),
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.all(AppSpacing.sm),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Text(
                          channel.name,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: theme.textTheme.bodyMedium?.copyWith(
                            color: palette.foreground,
                            fontWeight:
                                isSelected ? FontWeight.w500 : FontWeight.w400,
                          ),
                        ),
                        if (channel.category != null &&
                            channel.category!.isNotEmpty) ...[
                          const SizedBox(height: AppSpacing.xxs),
                          Text(
                            channel.category!,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: theme.textTheme.labelSmall?.copyWith(
                              color: palette.mutedForeground,
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ),
              ],
            ),
            Positioned(
              top: AppSpacing.xs,
              right: AppSpacing.xs,
              child: _buildFavoriteButton(context),
            ),
            if (isSelected)
              Positioned(
                top: AppSpacing.sm,
                left: AppSpacing.sm,
                child: Container(
                  width: 22,
                  height: 22,
                  decoration: BoxDecoration(
                    color: palette.primary,
                    borderRadius: BorderRadius.circular(AppRadius.row),
                  ),
                  child: Icon(
                    Icons.check_rounded,
                    size: 14,
                    color: palette.primaryForeground,
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget _buildFavoriteButton(BuildContext context) {
    final palette = context.palette;
    return SizedBox(
      width: AppMetrics.hitTarget,
      height: AppMetrics.hitTarget,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: onFavoriteToggle,
          borderRadius: BorderRadius.circular(AppRadius.md),
          hoverColor: palette.muted,
          splashFactory: NoSplash.splashFactory,
          child: Center(
            child: Container(
              width: 32,
              height: 32,
              decoration: BoxDecoration(
                color: palette.card.withValues(alpha: 0.94),
                borderRadius: BorderRadius.circular(AppRadius.md),
                border: Border.all(color: palette.border),
              ),
              child: Icon(
                isFavorite
                    ? Icons.favorite_rounded
                    : Icons.favorite_border_rounded,
                size: 17,
                color: isFavorite ? palette.primary : palette.mutedForeground,
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildLogo(BuildContext context) {
    final palette = context.palette;
    final fallback = Center(
      child: Icon(
        Icons.tv_rounded,
        size: 30,
        color: palette.mutedForeground,
      ),
    );
    if (channel.logoUrl == null || channel.logoUrl!.isEmpty) {
      return fallback;
    }

    return Padding(
      padding: const EdgeInsets.all(AppSpacing.md),
      child: CachedNetworkImage(
        imageUrl: channel.logoUrl!,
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
      ),
    );
  }
}
