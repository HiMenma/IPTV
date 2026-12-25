import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:uuid/uuid.dart';
import 'package:file_picker/file_picker.dart';
import '../../models/configuration.dart';
import '../../theme/app_theme.dart';
import '../../utils/app_logger.dart';
import '../../viewmodels/configuration_viewmodel.dart';
import '../widgets/alma_surface.dart';

class ConfigurationScreen extends StatefulWidget {
  final Configuration? configuration;

  const ConfigurationScreen({super.key, this.configuration});

  @override
  State<ConfigurationScreen> createState() => _ConfigurationScreenState();
}

class _ConfigurationScreenState extends State<ConfigurationScreen> {
  final _formKey = GlobalKey<FormState>();
  final _nameController = TextEditingController();
  final _urlController = TextEditingController();
  final _usernameController = TextEditingController();
  final _passwordController = TextEditingController();

  ConfigType _selectedType = ConfigType.m3uNetwork;
  String? _localFilePath;
  bool _isLoading = false;

  @override
  void initState() {
    super.initState();
    if (widget.configuration != null) {
      _nameController.text = widget.configuration!.name;
      _selectedType = widget.configuration!.type;

      final creds = widget.configuration!.credentials;
      if (_selectedType == ConfigType.xtream) {
        _urlController.text = creds['serverUrl'] ?? '';
        _usernameController.text = creds['username'] ?? '';
        _passwordController.text = creds['password'] ?? '';
      } else if (_selectedType == ConfigType.m3uNetwork ||
          _selectedType == ConfigType.directLink) {
        _urlController.text = creds['url'] ?? '';
      } else if (_selectedType == ConfigType.m3uLocal) {
        _localFilePath = creds['filePath'];
      }
    }
  }

  @override
  void dispose() {
    _nameController.dispose();
    _urlController.dispose();
    _usernameController.dispose();
    _passwordController.dispose();
    super.dispose();
  }

  Future<void> _pickM3UFile() async {
    final result = await FilePicker.platform.pickFiles(
      type: FileType.custom,
      allowedExtensions: ['m3u', 'm3u8'],
    );

    if (result != null && result.files.single.path != null) {
      setState(() {
        _localFilePath = result.files.single.path;
        if (_nameController.text.isEmpty) {
          _nameController.text = result.files.single.name;
        }
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        title: Text(
          widget.configuration == null
              ? 'Add Configuration'
              : 'Edit Configuration',
        ),
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(1),
          child:
              Divider(height: 1, thickness: 1, color: context.palette.border),
        ),
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.xl),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 560),
            child: AlmaSurface(
              padding: const EdgeInsets.all(AppSpacing.lg),
              child: Form(
                key: _formKey,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Source type',
                      style: theme.textTheme.titleMedium?.copyWith(
                        fontWeight: FontWeight.w500,
                        color: context.palette.foreground,
                      ),
                    ),
                    const SizedBox(height: AppSpacing.sm),
                    _buildSourceTypeSelector(),
                    const SizedBox(height: AppSpacing.lg),
                    TextFormField(
                      controller: _nameController,
                      decoration: const InputDecoration(
                        labelText: 'Friendly name',
                        prefixIcon: Icon(Icons.label_outline_rounded),
                      ),
                      validator: (value) =>
                          value == null || value.isEmpty ? 'Required' : null,
                    ),
                    const SizedBox(height: AppSpacing.md),
                    if (_selectedType == ConfigType.m3uLocal) ...[
                      ListTile(
                        contentPadding: const EdgeInsets.symmetric(
                          horizontal: AppSpacing.md,
                          vertical: AppSpacing.xs,
                        ),
                        title: Text(
                          _localFilePath == null
                              ? 'No file selected'
                              : 'Selected: ${_localFilePath!.split('/').last}',
                        ),
                        subtitle: Text(
                          _localFilePath ?? 'Pick a .m3u or .m3u8 file',
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                        leading: const Icon(Icons.insert_drive_file_outlined),
                        trailing: FilledButton(
                          onPressed: _pickM3UFile,
                          child: const Text('Pick file'),
                        ),
                        tileColor: context.palette.secondary,
                        shape: RoundedRectangleBorder(
                          side: BorderSide(
                            color: context.palette.border,
                          ),
                          borderRadius: BorderRadius.circular(AppRadius.row),
                        ),
                      ),
                    ] else if (_selectedType == ConfigType.xtream) ...[
                      TextFormField(
                        controller: _urlController,
                        decoration: const InputDecoration(
                          labelText: 'Server URL',
                          prefixIcon: Icon(Icons.computer_outlined),
                        ),
                        validator: (value) =>
                            value == null || value.isEmpty ? 'Required' : null,
                      ),
                      const SizedBox(height: AppSpacing.md),
                      TextFormField(
                        controller: _usernameController,
                        decoration: const InputDecoration(
                          labelText: 'Username',
                          prefixIcon: Icon(Icons.person_outline_rounded),
                        ),
                        validator: (value) =>
                            value == null || value.isEmpty ? 'Required' : null,
                      ),
                      const SizedBox(height: AppSpacing.md),
                      TextFormField(
                        controller: _passwordController,
                        decoration: const InputDecoration(
                          labelText: 'Password',
                          prefixIcon: Icon(Icons.lock_outline_rounded),
                        ),
                        obscureText: true,
                        validator: (value) =>
                            value == null || value.isEmpty ? 'Required' : null,
                      ),
                    ] else ...[
                      TextFormField(
                        controller: _urlController,
                        decoration: InputDecoration(
                          labelText: _selectedType == ConfigType.directLink
                              ? 'Stream URL'
                              : 'M3U playlist URL',
                          prefixIcon: const Icon(Icons.link),
                        ),
                        validator: (value) =>
                            value == null || value.isEmpty ? 'Required' : null,
                      ),
                    ],
                    const SizedBox(height: AppSpacing.xl),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton(
                        onPressed: _isLoading ? null : _saveConfiguration,
                        child: _isLoading
                            ? const SizedBox(
                                width: 18,
                                height: 18,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                ),
                              )
                            : Text(
                                widget.configuration == null
                                    ? 'Save & Add'
                                    : 'Update',
                              ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildSourceTypeSelector() {
    final theme = Theme.of(context);

    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth >= 520) {
          return SegmentedButton<ConfigType>(
            showSelectedIcon: false,
            segments: [
              for (final type in _configTypes)
                ButtonSegment(
                  value: type,
                  label: Text(_typeLabel(type)),
                  icon: Icon(_typeIcon(type), size: 16),
                ),
            ],
            selected: {_selectedType},
            onSelectionChanged: (Set<ConfigType> newSelection) {
              setState(() => _selectedType = newSelection.first);
            },
          );
        }

        return Wrap(
          spacing: AppSpacing.sm,
          runSpacing: AppSpacing.sm,
          children: [
            for (final type in _configTypes)
              ChoiceChip(
                label: Text(_typeLabel(type)),
                avatar: Icon(
                  _typeIcon(type),
                  size: 16,
                  color: context.palette.rowForeground,
                ),
                selected: _selectedType == type,
                onSelected: (_) => setState(() => _selectedType = type),
                showCheckmark: false,
                selectedColor: context.palette.sel,
                labelStyle: theme.textTheme.labelLarge?.copyWith(
                  fontWeight:
                      _selectedType == type ? FontWeight.w500 : FontWeight.w400,
                  color: context.palette.foreground,
                ),
                side: BorderSide(
                  color: _selectedType == type
                      ? context.palette.primary.withValues(alpha: 0.45)
                      : context.palette.border,
                ),
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(AppRadius.row),
                ),
              ),
          ],
        );
      },
    );
  }

  static const _configTypes = [
    ConfigType.m3uNetwork,
    ConfigType.m3uLocal,
    ConfigType.xtream,
    ConfigType.directLink,
  ];

  String _typeLabel(ConfigType type) {
    switch (type) {
      case ConfigType.m3uNetwork:
        return 'URL';
      case ConfigType.m3uLocal:
        return 'File';
      case ConfigType.xtream:
        return 'Xtream';
      case ConfigType.directLink:
        return 'Direct';
    }
  }

  IconData _typeIcon(ConfigType type) {
    switch (type) {
      case ConfigType.m3uNetwork:
        return Icons.link;
      case ConfigType.m3uLocal:
        return Icons.file_open;
      case ConfigType.xtream:
        return Icons.dns;
      case ConfigType.directLink:
        return Icons.play_circle;
    }
  }

  Future<void> _saveConfiguration() async {
    if (_selectedType == ConfigType.m3uLocal && _localFilePath == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Pick a .m3u or .m3u8 file first.')),
      );
      return;
    }
    if (!_formKey.currentState!.validate()) return;

    setState(() => _isLoading = true);
    try {
      final id = widget.configuration?.id ?? const Uuid().v4();
      final Map<String, dynamic> credentials = {};

      if (_selectedType == ConfigType.xtream) {
        credentials['serverUrl'] = _urlController.text.trim();
        credentials['username'] = _usernameController.text.trim();
        credentials['password'] = _passwordController.text.trim();
      } else if (_selectedType == ConfigType.m3uLocal) {
        credentials['filePath'] = _localFilePath;
      } else {
        credentials['url'] = _urlController.text.trim();
      }

      final config = Configuration(
        id: id,
        name: _nameController.text.trim(),
        type: _selectedType,
        credentials: credentials,
        createdAt: widget.configuration?.createdAt ?? DateTime.now(),
        updatedAt: DateTime.now(),
        orderIndex: widget.configuration?.orderIndex ?? 0,
      );

      if (widget.configuration == null) {
        await context.read<ConfigurationViewModel>().addConfiguration(config);
      } else {
        await context.read<ConfigurationViewModel>().updateConfiguration(
              config,
            );
      }
      if (mounted) Navigator.pop(context);
    } catch (e) {
      AppLogger.log('ConfigurationScreen: save failed: $e');
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text("Couldn't save this source. Try again."),
          ),
        );
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }
}
