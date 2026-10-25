import { useEffect, useState } from 'react'
import { Plus, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { FormGrid, FormLayout } from '@/framework/components/FormLayout'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import { Switch } from '@/framework/ui/switch'
import { useCreatePoll, errorMessage } from './api'

export interface PollCreateDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  topicId: string
}

const MAX_OPTIONS = 10

export function PollCreateDialog({ open, onOpenChange, topicId }: PollCreateDialogProps) {
  const { t } = useTranslation()
  const create = useCreatePoll()
  const [question, setQuestion] = useState('')
  const [multiple, setMultiple] = useState(false)
  const [options, setOptions] = useState<string[]>(['', ''])
  const [closesAt, setClosesAt] = useState('')
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!open) return
    setQuestion('')
    setMultiple(false)
    setOptions(['', ''])
    setClosesAt('')
    setError(null)
  }, [open])

  const updateOption = (index: number, value: string) =>
    setOptions((prev) => prev.map((item, i) => (i === index ? value : item)))

  const removeOption = (index: number) =>
    setOptions((prev) => (prev.length <= 2 ? prev : prev.filter((_, i) => i !== index)))

  const addOption = () => setOptions((prev) => (prev.length >= MAX_OPTIONS ? prev : [...prev, '']))

  const submit = async () => {
    if (create.isPending) return
    const trimmedQuestion = question.trim()
    const cleanedOptions = options.map((item) => item.trim()).filter(Boolean)

    if (!trimmedQuestion) {
      setError('forum.poll.questionRequired')
      return
    }
    if (cleanedOptions.length < 2) {
      setError('forum.poll.optionsRequired')
      return
    }
    if (options.length > MAX_OPTIONS) {
      setError('forum.poll.optionsLimit')
      return
    }
    if (closesAt) {
      const timestamp = new Date(closesAt).getTime()
      if (Number.isNaN(timestamp) || timestamp <= Date.now()) {
        setError('forum.poll.closesAtInvalid')
        return
      }
    }

    setError(null)
    try {
      await create.mutateAsync({
        topicId,
        input: {
          question: trimmedQuestion,
          multiple,
          options: cleanedOptions,
          ...(closesAt ? { closesAt: new Date(closesAt).toISOString() } : {}),
        },
      })
      toast.success(t('forum.poll.createSuccess'))
      onOpenChange(false)
    } catch (err) {
      toast.error(errorMessage(err, t('forum.poll.createFailed')))
    }
  }

  const formId = 'forum-poll-create-form'

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('forum.poll.createTitle')}
      description={t('forum.poll.createDesc')}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={() => onOpenChange(false)}
          >
            {t('common.cancel')}
          </Button>
          <Button
            type="submit"
            form={formId}
            className="min-h-11"
            disabled={create.isPending}
          >
            {create.isPending ? t('forum.poll.creating') : t('forum.poll.createSubmit')}
          </Button>
        </>
      }
    >
      <FormLayout id={formId} onSubmit={(event) => { event.preventDefault(); void submit() }} showRequiredHint>
        <FormGrid cols={1}>
          <div className="space-y-2">
            <Label htmlFor="forum-poll-question">{t('forum.poll.question')}</Label>
            <Input
              id="forum-poll-question"
              value={question}
              onChange={(event) => setQuestion(event.target.value)}
              placeholder={t('forum.poll.questionPlaceholder')}
              maxLength={255}
            />
          </div>

          <div className="flex min-h-11 items-center justify-between gap-3">
            <Label htmlFor="forum-poll-multiple">{t('forum.poll.multiple')}</Label>
            <Switch id="forum-poll-multiple" checked={multiple} onCheckedChange={setMultiple} />
          </div>

          <div className="space-y-2">
            <Label>{t('forum.poll.options')}</Label>
            <div className="space-y-2">
              {options.map((option, index) => (
                <div key={index} className="flex items-center gap-2">
                  <Input
                    value={option}
                    onChange={(event) => updateOption(index, event.target.value)}
                    placeholder={t('forum.poll.optionPlaceholder')}
                    aria-label={t('forum.poll.option', { index: index + 1 })}
                    maxLength={255}
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="min-h-11 min-w-11 shrink-0"
                    aria-label={t('forum.poll.removeOption')}
                    disabled={options.length <= 2}
                    onClick={() => removeOption(index)}
                  >
                    <Trash2 aria-hidden="true" />
                  </Button>
                </div>
              ))}
            </div>
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              disabled={options.length >= MAX_OPTIONS}
              onClick={addOption}
            >
              <Plus aria-hidden="true" />
              {t('forum.poll.addOption')}
            </Button>
            <p className="text-xs text-muted-foreground">
              {t('forum.poll.optionsHint', { max: MAX_OPTIONS })}
            </p>
          </div>

          <div className="space-y-2">
            <Label htmlFor="forum-poll-closes-at">{t('forum.poll.closesAt')}</Label>
            <Input
              id="forum-poll-closes-at"
              type="datetime-local"
              value={closesAt}
              onChange={(event) => setClosesAt(event.target.value)}
            />
            <p className="text-xs text-muted-foreground">{t('forum.poll.closesAtHint')}</p>
          </div>

          {error ? (
            <p className="text-sm text-destructive" role="alert">
              {t(error)}
            </p>
          ) : null}
        </FormGrid>
      </FormLayout>
    </ResponsiveDialog>
  )
}
