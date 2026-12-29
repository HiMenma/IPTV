import 'package:flutter/material.dart';

import '../../models/configuration.dart';
import '../../theme/app_theme.dart';
import '../../utils/date_format.dart';
import 'alma_surface.dart';

class ConfigurationCard extends StatelessWidget {
  final Configuration configuration;
  final VoidCallback onTap;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  final VoidCallback onClearCache;
  final bool isReordering;
  final Widget? dragHandle;

  const ConfigurationCard({
    super.key,
    required this.configuration,
    required this.onTap,
    required this.onEdit,
    required this.onDelete,
    required this.onClearCache,
    this.isReordering = false,
    this.dragHandle,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = context.palette;

    return AlmaSurface(
      onTap: isReordering ? null : onTap,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.sm,
      ),
      child: Row(
        children: [
          if (isReordering) ...[
            if (dragHandle != null) dragHandle!,
            const SizedBox(width: AppSpacing.xs),
          ],
          _buildTypeIcon(context),
          const SizedBox(width: AppSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  configuration.name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.titleMedium?.copyWith(
                    color: palette.foreground,
                  ),
                ),
                const SizedBox(height: AppSpacing.xxs),
                Wrap(
                  spacing: AppSpacing.sm,
                  runSpacing: AppSpacing.xs,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    if (configuration.lastRefreshed != null)
                      Text(
                        'Updated ${formatDateTime(context, configuration.lastRefreshed!)}',
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: palette.mutedForeground,
                        ),
                      )
                    else
                      Text(
                        'Not loaded yet',
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: palette.mutedForeground,
                        ),
                      ),
                    if (configuration.type == ConfigType.xtream &&
                        configuration.accountStatus != null)
                      _buildAccountStatus(context),
                    if (configuration.type == ConfigType.xtream &&
                        configuration.expirationDate != null)
                      _buildExpiration(context),
                  ],
                ),
              ],
            ),
          ),
          if (!isReordering)
            PopupMenuButton<String>(
              tooltip: 'More options',
              padding: EdgeInsets.zero,
              icon: Icon(
                Icons.more_horiz_rounded,
                size: 18,
                color: palette.mutedForeground,
              ),
              onSelected: (value) {
                switch (value) {
                  case 'edit':
                    onEdit();
                  case 'clear_cache':
                    onClearCache();
                  case 'delete':
                    onDelete();
                }
              },
              itemBuilder: (context) => [
                const PopupMenuItem(
                  value: 'edit',
                  child: _MenuRow(icon: Icons.edit_outlined, label: 'Edit'),
                ),
                const PopupMenuItem(
                  value: 'clear_cache',
                  child: _MenuRow(
                    icon: Icons.cleaning_services_outlined,
                    label: 'Clear cache',
                  ),
                ),
                PopupMenuItem(
                  value: 'delete',
                  child: _MenuRow(
                    icon: Icons.delete_outline_rounded,
                    label: 'Delete',
                    color: palette.destructive,
                  ),
                ),
              ],
            ),
        ],
      ),
    );
  }

  Widget _buildAccountStatus(BuildContext context) {
    final theme = Theme.of(context);
    final palette = context.palette;
    final isActive = configuration.accountStatus?.toLowerCase() == 'active';
    final color = isActive ? palette.success : palette.destructive;

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(
          isActive
              ? Icons.check_circle_outline_rounded
              : Icons.error_outline_rounded,
          size: 14,
          color: color,
        ),
        const SizedBox(width: AppSpacing.xs),
        Text(
          configuration.accountStatus!,
          style: theme.textTheme.bodySmall?.copyWith(
            color: color,
            fontWeight: FontWeight.w500,
          ),
        ),
      ],
    );
  }

  Widget _buildExpiration(BuildContext context) {
    final theme = Theme.of(context);
    final palette = context.palette;
    final expiration = configuration.expirationDate!;
    final daysLeft = expiration.difference(DateTime.now()).inDays;
    final color = daysLeft < 7 ? palette.destructive : palette.mutedForeground;

    return Text(
      'Expires ${formatDate(context, expiration)}',
      style: theme.textTheme.bodySmall?.copyWith(color: color),
    );
  }

  Widget _buildTypeIcon(BuildContext context) {
    final palette = context.palette;

    return Container(
      width: 40,
      height: 40,
      decoration: BoxDecoration(
        color: palette.secondary,
        borderRadius: BorderRadius.circular(AppRadius.md),
      ),
      child: Icon(
        switch (configuration.type) {
          ConfigType.xtream => Icons.dns_outlined,
          ConfigType.m3uNetwork => Icons.link_rounded,
          ConfigType.m3uLocal => Icons.folder_outlined,
          ConfigType.directLink => Icons.play_circle_outline_rounded,
        },
        size: 18,
        color: palette.rowForeground,
      ),
    );
  }
}

class _MenuRow extends StatelessWidget {
  final IconData icon;
  final String label;
  final Color? color;

  const _MenuRow({required this.icon, required this.label, this.color});

  @override
  Widget build(BuildContext context) {
    final palette = context.palette;
    final foreground = color ?? palette.foreground;
    return Row(
      children: [
        Icon(icon, size: 16, color: foreground),
        const SizedBox(width: AppSpacing.sm),
        Text(
          label,
          style: Theme.of(
            context,
          ).textTheme.labelLarge?.copyWith(color: foreground),
        ),
      ],
    );
  }
}
