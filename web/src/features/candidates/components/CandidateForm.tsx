import { useEffect, useState } from 'react'
import { useForm, useFieldArray, type FieldPath } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { ImagePlus, Plus, Trash2 } from 'lucide-react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import type { ApiError } from '@/lib/http'
import type { Candidate } from '../types'

const skillSchema = z.object({ value: z.string().min(1, 'Skill cannot be empty') })

const baseSchema = z.object({
  first_name: z.string().min(1, 'First name is required'),
  last_name: z.string().min(1, 'Last name is required'),
  email: z.string().min(1, 'Email is required').email('Enter a valid email address'),
  phone: z.string().min(1, 'Phone number is required'),
  skills: z.array(skillSchema),
})

const createSchema = baseSchema.extend({
  picture: z.instanceof(File, { message: 'Please select a profile picture' }),
})

const editSchema = baseSchema.extend({
  picture: z.instanceof(File).optional(),
})

type CreateValues = z.infer<typeof createSchema>
type EditValues = z.infer<typeof editSchema>
type FormValues = CreateValues | EditValues

interface CandidateFormProps {
  mode: 'create' | 'edit'
  defaultCandidate?: Candidate
  isPending: boolean
  error: ApiError | null
  onSubmit: (data: FormData) => void
  onCancel: () => void
}

function buildFormData(values: FormValues): FormData {
  const fd = new FormData()
  fd.append('first_name', values.first_name)
  fd.append('last_name', values.last_name)
  fd.append('email', values.email)
  fd.append('phone', values.phone)
  if (values.picture instanceof File) fd.append('picture', values.picture)
  values.skills.forEach((s) => fd.append('skills', s.value))
  return fd
}

function initials(first: string, last: string) {
  return `${first?.[0] ?? ''}${last?.[0] ?? ''}`.toUpperCase()
}

function FieldError({ message }: { message?: string }) {
  if (!message) return null
  return <p className="text-xs text-red-600 mt-1">{message}</p>
}

export function CandidateForm({
  mode,
  defaultCandidate,
  isPending,
  error,
  onSubmit,
  onCancel,
}: CandidateFormProps) {
  const schema = mode === 'create' ? createSchema : editSchema
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      first_name: defaultCandidate?.first_name ?? '',
      last_name: defaultCandidate?.last_name ?? '',
      email: defaultCandidate?.email ?? '',
      phone: defaultCandidate?.phone ?? '',
      picture: undefined,
      skills: (defaultCandidate?.skills ?? []).map((v) => ({ value: v })),
    },
  })

  const { fields, append, remove } = useFieldArray({ control: form.control, name: 'skills' })
  const [preview, setPreview] = useState<string | null>(defaultCandidate?.picture ?? null)

  const firstName = form.watch('first_name')
  const lastName = form.watch('last_name')

  useEffect(() => {
    if (!error) return
    error.errors.forEach((e) => {
      if (e.field) form.setError(e.field as FieldPath<FormValues>, { message: e.message })
    })
  }, [error, form])

  function handleSubmit(values: FormValues) {
    onSubmit(buildFormData(values))
  }

  return (
    <form onSubmit={form.handleSubmit(handleSubmit)} className="space-y-5">
      <div className="flex items-center gap-4 rounded-xl border border-slate-200 bg-slate-50 p-4">
        <Avatar className="size-16 ring-4 ring-white shadow-sm shrink-0">
          {preview && <AvatarImage src={preview} alt="Preview" />}
          <AvatarFallback className="bg-indigo-100 text-indigo-700 font-semibold">
            {initials(firstName, lastName) || <ImagePlus className="size-5" />}
          </AvatarFallback>
        </Avatar>
        <div className="min-w-0 flex-1 space-y-1">
          <Label htmlFor="picture" className="text-xs font-medium uppercase tracking-wider text-slate-500">
            Profile picture
            {mode === 'edit' && (
              <span className="ml-1 text-slate-400 normal-case tracking-normal">
                (optional)
              </span>
            )}
          </Label>
          <Input
            id="picture"
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="bg-white"
            onChange={(e) => {
              const file = e.target.files?.[0]
              form.setValue('picture', file as File)
              if (file) setPreview(URL.createObjectURL(file))
            }}
          />
          <FieldError message={form.formState.errors.picture?.message as string | undefined} />
        </div>
      </div>

      <div className="grid grid-cols-2 gap-4">
        <div>
          <Label htmlFor="first_name">First name</Label>
          <Input id="first_name" className="mt-1.5" {...form.register('first_name')} />
          <FieldError message={form.formState.errors.first_name?.message} />
        </div>
        <div>
          <Label htmlFor="last_name">Last name</Label>
          <Input id="last_name" className="mt-1.5" {...form.register('last_name')} />
          <FieldError message={form.formState.errors.last_name?.message} />
        </div>
      </div>

      <div>
        <Label htmlFor="email">Email</Label>
        <Input id="email" type="email" className="mt-1.5" {...form.register('email')} />
        <FieldError message={form.formState.errors.email?.message} />
      </div>

      <div>
        <Label htmlFor="phone">Phone</Label>
        <Input id="phone" className="mt-1.5" {...form.register('phone')} />
        <FieldError message={form.formState.errors.phone?.message} />
      </div>

      <div>
        <div className="flex items-center justify-between">
          <Label>Skills</Label>
          <Button type="button" variant="ghost" size="sm" onClick={() => append({ value: '' })}>
            <Plus className="size-3.5" />
            Add skill
          </Button>
        </div>
        {fields.length === 0 ? (
          <p className="mt-2 rounded-lg border border-dashed border-slate-200 bg-slate-50 px-3 py-3 text-xs text-slate-500 text-center">
            No skills added yet
          </p>
        ) : (
          <div className="mt-2 space-y-2">
            {fields.map((field, index) => (
              <div key={field.id}>
                <div className="flex gap-2">
                  <Input
                    {...form.register(`skills.${index}.value`)}
                    placeholder="e.g. TypeScript"
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() => remove(index)}
                  >
                    <Trash2 className="size-4 text-slate-400" />
                  </Button>
                </div>
                <FieldError message={form.formState.errors.skills?.[index]?.value?.message} />
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="flex gap-2 pt-2 border-t border-slate-100">
        <Button type="button" variant="outline" onClick={onCancel} disabled={isPending} className="flex-1">
          Cancel
        </Button>
        <Button type="submit" disabled={isPending} className="flex-1">
          {isPending ? 'Saving…' : mode === 'create' ? 'Create' : 'Save changes'}
        </Button>
      </div>
    </form>
  )
}
