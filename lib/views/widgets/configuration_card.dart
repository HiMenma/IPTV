import 'package:flutter/material.dart';

import '../../models/configuration.dart';
import '../../theme/app_theme.dart';
import '../../utils/date_format.dart';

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
    final scheme = theme.colorScheme;

    return Card(
      child: InkWell(
        onTap: isReordering ? null : onTap,
        borderRadius: BorderRadius.circular(AppRadius.md),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          child: Row(
            children: [
              if (isReordering) ...[
                if (dragHandle != null) dragHandle!,
                const SizedBox(width: 4),
              ],
              _buildTypeIcon(context),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      configuration.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: theme.textTheme.titleMedium,
                    ),
                    const SizedBox(height: 2),
                    Wrap(
                      spacing: AppSpacing.sm,
                      runSpacing: AppSpacing.xs,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        if (configuration.lastRefreshed != null)
                          Text(
                            'Updated ${formatDateTime(context, configuration.lastRefreshed!)}',
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: scheme.onSurfaceVariant,
                            ),
                          )
                        else
                          Text(
                            'Not loaded yet',
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: scheme.onSurfaceVariant,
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
                      child: _MenuRow(icon: Icons.edit, label: 'Edit'),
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
                        icon: Icons.delete_outline,
                        label: 'Delete',
                        color: scheme.error,
                      ),
                    ),
                  ],
                ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildAccountStatus(BuildContext context) {
    final theme = Theme.of(context);
    final isActive = configuration.accountStatus?.toLowerCase() == 'active';
    final color = isActive
        ? theme.colorScheme.primary
        : theme.colorScheme.error;

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(
          isActive ? Icons.check_circle_outline : Icons.error_outline,
          size: 16,
          color: color,
        ),
        const SizedBox(width: 4),
        Text(
          configuration.accountStatus!,
          style: theme.textTheme.bodySmall?.copyWith(
            color: color,
            fontWeight: FontWeight.w600,
          ),
        ),
      ],
    );
  }

  Widget _buildExpiration(BuildContext context) {
    final theme = Theme.of(context);
    final expiration = configuration.expirationDate!;
    final daysLeft = expiration.difference(DateTime.now()).inDays;
    final color = daysLeft < 7
        ? theme.colorScheme.error
        : theme.colorScheme.onSurfaceVariant;

    return Text(
      'Expires ${formatDate(context, expiration)}',
      style: theme.textTheme.bodySmall?.copyWith(color: color),
    );
  }

  Widget _buildTypeIcon(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;

    return Container(
      width: 40,
      height: 40,
      decoration: BoxDecoration(
        color: scheme.surfaceContainerHighest,
        shape: BoxShape.circle,
      ),
      child: Icon(
        switch (configuration.type) {
          ConfigType.xtream => Icons.dns,
          ConfigType.m3uNetwork => Icons.link,
          ConfigType.m3uLocal => Icons.folder,
          ConfigType.directLink => Icons.play_circle,
        },
        size: 20,
        color: scheme.onSurfaceVariant,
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
    return Row(
      children: [
        Icon(icon, size: 20, color: color),
        const SizedBox(width: 8),
        Text(label, style: TextStyle(color: color)),
      ],
    );
  }
}
